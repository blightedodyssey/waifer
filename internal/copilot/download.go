package copilot

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

const (
	runtimeName = "llama-server.exe"
	modelName   = "waifer-palette.gguf"
	modelBytes  = 491_400_032
)

type downloadAsset struct {
	url      string
	digest   string
	maxBytes int64
}

var modelAsset = downloadAsset{
	url:      "https://huggingface.co/Qwen/Qwen2.5-0.5B-Instruct-GGUF/resolve/6dd44a1fb35d11b5d1b28902876ce3cc9e882d0e/qwen2.5-0.5b-instruct-q4_k_m.gguf",
	digest:   "74a4da8c9fdbcd15bd1f6d01d621410d31c6fc00986f5eb687824e7b93d7a9db",
	maxBytes: 500_000_000,
}

var cpuRuntime = downloadAsset{
	url:      "https://github.com/ggml-org/llama.cpp/releases/download/b12753/llama-b12753-bin-win-cpu-x64.zip",
	digest:   "c18d187d435fe90392e98a7ad1b60cce13d5e6483f80b09154b218fd0cc1bead",
	maxBytes: 40_000_000,
}

// Download installs the pinned model, and the CPU runtime when a slim build
// has no runtime yet. The existing bundled runtime directory is read-only here.
func (r *Runtime) Download(ctx context.Context) (RuntimeStatus, error) {
	if !r.downloadMu.TryLock() {
		return r.Status(), fmt.Errorf("the palette model is already downloading")
	}
	defer r.downloadMu.Unlock()
	if !supportedRuntime() {
		return r.Status(), fmt.Errorf("the palette model installer requires Windows amd64")
	}
	executable, model := findAssets()
	if executable != "" && model != "" {
		return r.Status(), nil
	}
	destination := userAssetDir()
	if destination == "" {
		return r.Status(), fmt.Errorf("LOCALAPPDATA is unavailable")
	}
	if err := os.MkdirAll(destination, 0700); err != nil {
		return r.Status(), fmt.Errorf("create palette runtime directory: %w", err)
	}
	client := &http.Client{
		Timeout: 15 * time.Minute,
		CheckRedirect: func(req *http.Request, via []*http.Request) error {
			if req.URL.Scheme != "https" || len(via) >= 10 {
				return fmt.Errorf("invalid palette asset redirect")
			}
			return nil
		},
	}
	if executable == "" {
		if err := downloadRuntime(ctx, client, destination); err != nil {
			return r.Status(), err
		}
	}
	if model == "" {
		if err := fetchVerified(ctx, client, modelAsset, filepath.Join(destination, modelName)); err != nil {
			return r.Status(), fmt.Errorf("install palette model: %w", err)
		}
	}
	return r.Status(), nil
}

func fetchVerified(ctx context.Context, client *http.Client, asset downloadAsset, destination string) error {
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, asset.url, nil)
	if err != nil {
		return err
	}
	response, err := client.Do(request)
	if err != nil {
		return fmt.Errorf("download asset: %w", err)
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK || response.ContentLength > asset.maxBytes {
		return fmt.Errorf("asset server returned an invalid response (HTTP %d)", response.StatusCode)
	}
	tmp, err := os.CreateTemp(filepath.Dir(destination), ".waifer-download-*")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	digest := sha256.New()
	size, copyErr := io.Copy(io.MultiWriter(tmp, digest), io.LimitReader(response.Body, asset.maxBytes+1))
	closeErr := tmp.Close()
	if copyErr != nil {
		return copyErr
	}
	if closeErr != nil {
		return closeErr
	}
	if size > asset.maxBytes || !strings.EqualFold(hex.EncodeToString(digest.Sum(nil)), asset.digest) {
		return fmt.Errorf("palette asset failed checksum verification")
	}
	return os.Rename(tmp.Name(), destination)
}

func downloadRuntime(ctx context.Context, client *http.Client, destination string) error {
	staging, err := os.MkdirTemp(destination, ".waifer-runtime-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(staging)
	archive := filepath.Join(staging, "runtime.zip")
	if err := fetchVerified(ctx, client, cpuRuntime, archive); err != nil {
		return fmt.Errorf("install llama-server runtime: %w", err)
	}
	return installRuntimeArchive(archive, staging, destination)
}

var assetFilename = regexp.MustCompile(`^[a-zA-Z0-9_.-]+$`)

func installRuntimeArchive(archive, staging, destination string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()
	var size uint64
	files := make(map[string]bool)
	for _, entry := range reader.File {
		if entry.FileInfo().IsDir() {
			continue
		}
		name := strings.ToLower(path.Base(entry.Name))
		if !fs.ValidPath(entry.Name) || strings.ContainsAny(entry.Name, "\\:") || !entry.Mode().IsRegular() || !assetFilename.MatchString(name) {
			return fmt.Errorf("invalid runtime archive path")
		}
		if name != runtimeName && !strings.HasSuffix(name, ".dll") && !strings.HasPrefix(name, "license") {
			continue
		}
		if files[name] || entry.UncompressedSize64 > 128<<20-size {
			return fmt.Errorf("runtime archive contains duplicate or oversized files")
		}
		size += entry.UncompressedSize64
		files[name] = true
		if err := stageRuntimeFile(entry, filepath.Join(staging, name)); err != nil {
			return err
		}
	}
	if !files[runtimeName] {
		return fmt.Errorf("runtime archive is missing %s", runtimeName)
	}
	// Publish the executable last so discovery cannot start a partial runtime.
	for name := range files {
		if name != runtimeName {
			if err := os.Rename(filepath.Join(staging, name), filepath.Join(destination, name)); err != nil {
				return err
			}
		}
	}
	return os.Rename(filepath.Join(staging, runtimeName), filepath.Join(destination, runtimeName))
}

func stageRuntimeFile(entry *zip.File, destination string) error {
	source, err := entry.Open()
	if err != nil {
		return err
	}
	defer source.Close()
	file, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if err != nil {
		return err
	}
	_, copyErr := io.Copy(file, source)
	closeErr := file.Close()
	if copyErr != nil {
		return copyErr
	}
	return closeErr
}

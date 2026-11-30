package copilot

import (
	"bufio"
	"context"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"sync"
	"time"
)

// Runtime is ready to use as a zero value and belongs to one Waifer instance.
type Runtime struct {
	startMu    sync.Mutex
	downloadMu sync.Mutex
	mu         sync.Mutex
	server     *server
	closed     bool
}

type RuntimeStatus struct {
	Available         bool  `json:"available"`
	ModelInstalled    bool  `json:"modelInstalled"`
	RuntimeInstalled  bool  `json:"runtimeInstalled"`
	DownloadSizeBytes int64 `json:"downloadSizeBytes"`
}

type childProcess struct {
	output io.ReadCloser
	done   <-chan struct{}
	stop   func()
}

type server struct {
	childProcess
	address string
	token   string
}

func (r *Runtime) Status() RuntimeStatus {
	executable, model := findAssets()
	supported := supportedRuntime()
	size := int64(0)
	if supported {
		if executable == "" {
			size += 24_100_000
		}
		if model == "" {
			size += modelBytes
		}
	}
	return RuntimeStatus{
		Available:         supported && executable != "" && model != "",
		ModelInstalled:    model != "",
		RuntimeInstalled:  supported && executable != "",
		DownloadSizeBytes: size,
	}
}

func userAssetDir() string {
	dir := os.Getenv("LOCALAPPDATA")
	if !filepath.IsAbs(dir) {
		return ""
	}
	return filepath.Join(dir, "Waifer", "runtime")
}

func findAssets() (executable, model string) {
	bundled := ""
	if exe, err := os.Executable(); err == nil {
		bundled = filepath.Join(filepath.Dir(exe), "runtime")
	}
	for _, dir := range []string{bundled, userAssetDir()} {
		if dir == "" {
			continue
		}
		if path := filepath.Join(dir, runtimeName); executable == "" && isRegularAsset(path) {
			executable = path
		}
		if path := filepath.Join(dir, modelName); model == "" && isRegularAsset(path) {
			model = path
		}
	}
	return executable, model
}

func isRegularAsset(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.Mode().IsRegular() && info.Size() > 0
}

// Completion returns the constrained raw palette JSON from the on-device model.
func (r *Runtime) Completion(ctx context.Context, prompt string, light bool) (string, error) {
	prompt, err := validatePrompt(prompt)
	if err != nil {
		return "", err
	}
	local, err := r.readyServer(ctx, loopbackClient)
	if err != nil {
		return "", err
	}
	requestCtx, cancel := context.WithTimeout(ctx, 60*time.Second)
	defer cancel()
	return infer(requestCtx, loopbackClient, local.address+"/v1/chat/completions", "waifer-palette", local.token, prompt, light)
}

var loopbackClient = &http.Client{
	Transport:     &http.Transport{DialContext: (&net.Dialer{Timeout: time.Second}).DialContext},
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

func (r *Runtime) readyServer(ctx context.Context, client *http.Client) (*server, error) {
	r.startMu.Lock()
	defer r.startMu.Unlock()
	r.mu.Lock()
	if r.closed {
		r.mu.Unlock()
		return nil, fmt.Errorf("local palette runtime is closing")
	}
	if existing := r.server; existing != nil {
		select {
		case <-existing.done:
			existing.stop()
			r.server = nil
		default:
			r.mu.Unlock()
			return existing, nil
		}
	}
	executable, model := findAssets()
	if executable == "" || model == "" || !supportedRuntime() {
		r.mu.Unlock()
		return nil, fmt.Errorf("the local palette model is unavailable")
	}
	token := rand.Text()
	args := []string{"--model", model, "--alias", "waifer-palette", "--host", "127.0.0.1", "--port", "0", "--ctx-size", "2048", "--parallel", "1", "--n-gpu-layers", "0", "--no-webui"}
	child, err := launchChild(executable, args, token)
	if err != nil {
		r.mu.Unlock()
		return nil, fmt.Errorf("start local palette runtime: %w", err)
	}
	local := &server{childProcess: child, token: token}
	r.server = local
	r.mu.Unlock()

	addresses := make(chan string, 1)
	go readStartupAddress(local.output, addresses)
	startupCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	address, err := waitForAddress(startupCtx, local.done, addresses)
	if err == nil {
		err = checkReady(startupCtx, client, address, token, local.done)
	}
	if err != nil {
		r.mu.Lock()
		local.stop()
		r.server = nil
		r.mu.Unlock()
		return nil, err
	}
	local.address = address
	return local, nil
}

func readStartupAddress(output io.ReadCloser, addresses chan<- string) {
	defer output.Close()
	defer close(addresses)
	scanner := bufio.NewScanner(output)
	scanner.Buffer(make([]byte, 4096), 64<<10)
	for scanner.Scan() {
		if address := listeningAddress(scanner.Text()); address != "" {
			addresses <- address
			break
		}
	}
	// Keep draining the child's log pipe for its entire lifetime.
	_, _ = io.Copy(io.Discard, output)
}

var listeningLine = regexp.MustCompile(`listening on (http://127\.0\.0\.1:([0-9]{1,5}))(?:[[:space:]]|$)`)

func listeningAddress(line string) string {
	matches := listeningLine.FindStringSubmatch(line)
	if len(matches) != 3 {
		return ""
	}
	port, err := strconv.Atoi(matches[2])
	if err != nil || port < 1 || port > 65535 {
		return ""
	}
	return matches[1]
}

func waitForAddress(ctx context.Context, done <-chan struct{}, addresses <-chan string) (string, error) {
	select {
	case address, ok := <-addresses:
		if ok {
			return address, nil
		}
	case <-done:
	case <-ctx.Done():
		return "", fmt.Errorf("local palette runtime did not report a loopback address: %w", ctx.Err())
	}
	return "", fmt.Errorf("local palette runtime exited before listening")
}

func checkReady(ctx context.Context, client *http.Client, address, token string, done <-chan struct{}) error {
	ticker := time.NewTicker(125 * time.Millisecond)
	defer ticker.Stop()
	for {
		probe, cancel := context.WithTimeout(ctx, time.Second)
		healthy := probeStatus(probe, client, address+"/health", token) == http.StatusOK
		cancel()
		if healthy {
			if err := checkAuthentication(ctx, client, address, token); err != nil {
				return err
			}
			return nil
		}
		select {
		case <-ctx.Done():
			return fmt.Errorf("local palette model did not become ready: %w", ctx.Err())
		case <-done:
			return fmt.Errorf("local palette runtime exited during startup")
		case <-ticker.C:
		}
	}
}

func checkAuthentication(ctx context.Context, client *http.Client, address, token string) error {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	endpoint := address + "/v1/models"
	if probeStatus(ctx, client, endpoint, "") != http.StatusUnauthorized || probeStatus(ctx, client, endpoint, token) != http.StatusOK {
		return fmt.Errorf("local palette runtime authentication failed")
	}
	return nil
}

func probeStatus(ctx context.Context, client *http.Client, url, token string) int {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return 0
	}
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	res, err := client.Do(req)
	if err != nil {
		return 0
	}
	defer res.Body.Close()
	_, _ = io.Copy(io.Discard, io.LimitReader(res.Body, 8192))
	return res.StatusCode
}

// Close kills a running helper and prevents new launches during shutdown.
func (r *Runtime) Close() {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.closed = true
	if r.server != nil {
		r.server.stop()
	}
}

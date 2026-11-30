package copilot

import (
	"archive/zip"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"aether/internal/color"
)

func TestInferenceSendsAuthenticatedSchemaAndRepairsContrast(t *testing.T) {
	want := map[string]any{"hue": "violet", "secondary": "teal", "saturation": "balanced", "depth": "deep"}
	modelJSON, err := json.Marshal(want)
	if err != nil {
		t.Fatal(err)
	}
	client := fixtureClient(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer test-key" {
			t.Errorf("unexpected inference request %s %s", r.Method, r.URL.Path)
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		data, _ := io.ReadAll(r.Body)
		if !strings.Contains(string(data), `"json_schema"`) || !strings.Contains(string(data), "stormy violet") {
			t.Errorf("missing schema or prompt: %s", data)
		}
		_ = json.NewEncoder(w).Encode(map[string]any{
			"choices": []map[string]any{{"message": map[string]string{"content": string(modelJSON)}}},
		})
	})
	colors, err := infer(context.Background(), client, "http://127.0.0.1:6161/v1/chat/completions", "waifer-palette", "test-key", "stormy violet", false)
	if err != nil {
		t.Fatal(err)
	}
	got, err := ParseModelPalette(colors, "stormy evening", false)
	if err != nil {
		t.Fatal(err)
	}
	if ratio := color.ContrastRatio(got.Colors[0], got.Colors[7]); ratio < 7 {
		t.Fatalf("model text contrast = %.2f", ratio)
	}
	if ratio := color.ContrastRatio(got.Colors[0], got.ExtendedColors["accent"]); ratio < 4.5 {
		t.Fatalf("model accent contrast = %.2f", ratio)
	}
}

// The model picks hues; the ANSI slots must keep their own hues so a warm
// mood can't paint the terminal's green and blue slots orange.
func TestModelMoodKeepsAnsiSlotHues(t *testing.T) {
	got, err := ParseModelPalette(`{"hue":"orange","secondary":"blue","saturation":"vivid","depth":"standard"}`, "warm sunset over the ocean", false)
	if err != nil {
		t.Fatal(err)
	}
	accent := color.HexToOKLCH(got.ExtendedColors["accent"]).H
	if accent < 30 || accent > 70 {
		t.Fatalf("accent hue %.0f, want orange", accent)
	}
	green := color.HexToOKLCH(got.Colors[2]).H
	blue := color.HexToOKLCH(got.Colors[4]).H
	if green < 110 || green > 170 || blue < 220 || blue > 290 {
		t.Fatalf("green slot hue %.0f, blue slot hue %.0f drifted", green, blue)
	}
}

func TestColorSynonymsOutrankModelGuess(t *testing.T) {
	got, err := ParseModelPalette(`{"hue":"teal","secondary":"violet","saturation":"muted","depth":"standard"}`, "lavender fields", false)
	if err != nil {
		t.Fatal(err)
	}
	if hue := color.HexToOKLCH(got.ExtendedColors["accent"]).H; hue < 270 || hue > 320 {
		t.Fatalf("lavender accent hue %.0f, want violet", hue)
	}
}

func TestModelMoodYieldsToNamedPreset(t *testing.T) {
	fromModel, err := ParseModelPalette(`{"hue":"red","secondary":"yellow","saturation":"vivid","depth":"standard"}`, "nord", false)
	if err != nil {
		t.Fatal(err)
	}
	if hue := color.HexToOKLCH(fromModel.ExtendedColors["accent"]).H; hue < 190 || hue > 240 {
		t.Fatalf("nord accent hue %.0f, want Nord's frost blue", hue)
	}
}

func TestModelPaletteRejectsExtraFieldsAndPartialColors(t *testing.T) {
	for _, data := range []string{
		`{"hue":"blue","secondary":"teal","saturation":"vivid","depth":"deep","wallpaper":"outside"}`,
		`{"hue":"chartreuse","secondary":"teal","saturation":"vivid","depth":"deep"}`,
		`{"colors":["#707070"],"accent":"#abcdef","secondary":"#abcdef"}`,
	} {
		if _, err := ParseModelPalette(data, "storm", false); err == nil {
			t.Fatalf("invalid output passed model validation: %s", data)
		}
	}
}

func TestListeningAddressRequiresLocalIPv4AndPort(t *testing.T) {
	for _, line := range []string{"listening on http://0.0.0.0:88", "listening on http://127.0.0.1:0", "listening on http://127.0.0.1:100/redirect"} {
		if got := listeningAddress(line); got != "" {
			t.Errorf("%q yielded %q", line, got)
		}
	}
	if got := listeningAddress("srv server: listening on http://127.0.0.1:6161"); got != "http://127.0.0.1:6161" {
		t.Errorf("listening address = %q", got)
	}
}

func TestDownloadRejectsCorruptionBeforePublishing(t *testing.T) {
	good := "GGUF signed fixture"
	bad := "GGUF bogus  fixture"
	digest := sha256.Sum256([]byte(good))
	body := bad
	client := fixtureClient(func(w http.ResponseWriter, _ *http.Request) {
		_, _ = io.WriteString(w, body)
	})
	path := filepath.Join(t.TempDir(), "waifer-palette.gguf")
	asset := downloadAsset{url: "https://example.invalid/model", digest: hex.EncodeToString(digest[:]), maxBytes: 64}
	if err := fetchVerified(context.Background(), client, asset, path); err == nil {
		t.Fatal("corrupt download succeeded")
	}
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatalf("invalid output was published: %v", err)
	}
	body = good
	if err := fetchVerified(context.Background(), client, asset, path); err != nil {
		t.Fatal(err)
	}
	data, err := os.ReadFile(path)
	if err != nil || string(data) != good {
		t.Fatalf("downloaded bytes %q, %v", data, err)
	}
}

func TestRuntimeArchiveStagesBeforePublishing(t *testing.T) {
	destination := t.TempDir()
	for _, invalid := range []bool{true, false} {
		archive := filepath.Join(t.TempDir(), "runtime.zip")
		file, err := os.Create(archive)
		if err != nil {
			t.Fatal(err)
		}
		writer := zip.NewWriter(file)
		files := []string{"nested/llama-server.exe", "nested/llama.dll"}
		if invalid {
			files = append(files, "../escaped.dll")
		}
		for _, entry := range files {
			out, err := writer.Create(entry)
			if err != nil {
				t.Fatal(err)
			}
			if _, err := io.WriteString(out, entry); err != nil {
				t.Fatal(err)
			}
		}
		if err := writer.Close(); err != nil {
			t.Fatal(err)
		}
		if err := file.Close(); err != nil {
			t.Fatal(err)
		}
		err = installRuntimeArchive(archive, t.TempDir(), destination)
		if !invalid && err != nil {
			t.Fatal(err)
		}
		if invalid && err == nil {
			t.Fatal("runtime archive allowed an unsafe path")
		}
		executable := filepath.Join(destination, runtimeName)
		if invalid && isRegularAsset(executable) {
			t.Fatal("runtime started publishing before ZIP validation finished")
		}
		if !invalid && (!isRegularAsset(executable) || !isRegularAsset(filepath.Join(destination, "llama.dll"))) {
			t.Fatal("runtime executable and companion DLL were not published")
		}
	}
}

type fixtureTransport func(*http.Request) (*http.Response, error)

func (f fixtureTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	return f(request)
}

func fixtureClient(handler http.HandlerFunc) *http.Client {
	return &http.Client{Transport: fixtureTransport(func(request *http.Request) (*http.Response, error) {
		recorder := httptest.NewRecorder()
		handler(recorder, request)
		return recorder.Result(), nil
	})}
}

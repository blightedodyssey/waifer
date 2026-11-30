package copilot

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func ptr(s string) *string { return &s }

func TestBYOKPersistsAndOnlyExposesMaskedHints(t *testing.T) {
	path := filepath.Join(t.TempDir(), "byok.json")
	store := NewKeyStore(path)
	status, err := store.Update(BYOKUpdate{Target: "cloudLLM", Provider: "openrouter", Key: ptr("sk-or-secret-1234")})
	if err != nil {
		t.Fatal(err)
	}
	if !status.CloudLLM.HasKey || status.CloudLLM.KeyHint != "…1234" {
		t.Fatalf("status = %+v", status)
	}
	encoded, _ := json.Marshal(status)
	if strings.Contains(string(encoded), "secret") {
		t.Fatalf("masked status leaks the key: %s", encoded)
	}

	// A nil key keeps the stored one; a reload sees the same config.
	if _, err := NewKeyStore(path).Update(BYOKUpdate{Target: "cloudLLM", Provider: "openrouter", Model: "x/y"}); err != nil {
		t.Fatal(err)
	}
	cfg, err := NewKeyStore(path).Load()
	if err != nil || cfg.CloudLLM.Key != "sk-or-secret-1234" || cfg.CloudLLM.Model != "x/y" {
		t.Fatalf("reloaded = %+v, %v", cfg, err)
	}

	// An empty key clears it.
	if _, err := store.Update(BYOKUpdate{Target: "cloudLLM", Provider: "openrouter", Key: ptr("")}); err != nil {
		t.Fatal(err)
	}
	if cfg, _ := store.Load(); cfg.CloudLLM.Key != "" {
		t.Fatal("key not cleared")
	}
	if info, err := os.Stat(path); err != nil || info.Size() == 0 {
		t.Fatalf("byok.json not written: %v", err)
	}
}

func TestBYOKRejectsUnknownProvidersAndPlainHTTP(t *testing.T) {
	store := NewKeyStore(filepath.Join(t.TempDir(), "byok.json"))
	cases := []BYOKUpdate{
		{Target: "cloudLLM", Provider: "mystery"},
		{Target: "pixelArt", Provider: "mystery"},
		{Target: "nope"},
		{Target: "cloudLLM", Provider: "custom", BaseURL: "http://example.com/v1", Model: "m"},
	}
	for _, u := range cases {
		if _, err := store.Update(u); err == nil {
			t.Errorf("accepted %+v", u)
		}
	}
	if _, err := store.Update(BYOKUpdate{Target: "cloudLLM", Provider: "custom", BaseURL: "http://localhost:11434/v1/", Model: "m"}); err != nil {
		t.Errorf("localhost http rejected: %v", err)
	}
	if _, err := store.Update(BYOKUpdate{Target: "pixelArt", Provider: "pixellab", Key: ptr("pl-key-abcdef")}); err != nil {
		t.Fatal(err)
	}
	if s, _ := store.Status(); s.PixelArt.Provider != "pixellab" || !s.PixelArt.HasKey {
		t.Fatalf("pixel-art status = %+v", s.PixelArt)
	}
}

func TestCloudCompletionUsesConfiguredEndpoint(t *testing.T) {
	if _, err := CloudCompletion(context.Background(), CloudLLMConfig{}, "rainy city", false); !errors.Is(err, ErrNoCloudLLM) {
		t.Fatalf("unconfigured: err = %v", err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		_ = json.NewDecoder(r.Body).Decode(&body)
		if r.URL.Path != "/v1/chat/completions" || r.Header.Get("Authorization") != "Bearer k-123" || body["model"] != "local-m" {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"choices": []map[string]any{{"message": map[string]string{
			"content": `{"hue":"blue","secondary":"teal","saturation":"muted","depth":"deep"}`}}}})
	}))
	defer server.Close()
	cfg := CloudLLMConfig{Provider: "custom", BaseURL: server.URL + "/v1", Model: "local-m", Key: "k-123"}
	out, err := CloudCompletion(context.Background(), cfg, "rainy city", false)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := ParseModelPalette(out, "rainy city", false); err != nil {
		t.Fatalf("cloud output not parseable: %v", err)
	}
}

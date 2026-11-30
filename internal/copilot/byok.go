package copilot

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// byok.go stores Tier 2 "bring your own key" providers: a cloud LLM fallback
// for palette refinement on machines that can't run the local model, and a
// pixel-art generator key. Keys live only in a local file with owner-only
// permissions; the UI only ever receives a masked hint, never the key.

// Cloud LLM providers with OpenAI-compatible chat endpoints.
var cloudPresets = map[string]struct{ chatURL, model string }{
	"openrouter": {"https://openrouter.ai/api/v1/chat/completions", "openai/gpt-4o-mini"},
	"gemini":     {"https://generativelanguage.googleapis.com/v1beta/openai/chat/completions", "gemini-2.0-flash"},
	"openai":     {"https://api.openai.com/v1/chat/completions", "gpt-4o-mini"},
	"custom":     {},
}

var pixelArtProviders = map[string]bool{"pixellab": true, "retro-diffusion": true}

type CloudLLMConfig struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseURL,omitempty"` // custom provider only, e.g. https://host/v1
	Model    string `json:"model,omitempty"`
	Key      string `json:"key,omitempty"`
}

type PixelArtConfig struct {
	Provider string `json:"provider"`
	Key      string `json:"key,omitempty"`
}

// BYOK is the stored configuration, keys included. It never goes to the UI.
type BYOK struct {
	CloudLLM CloudLLMConfig `json:"cloudLLM"`
	PixelArt PixelArtConfig `json:"pixelArt"`
}

// KeyStatus is what the UI sees for one provider.
type KeyStatus struct {
	Provider string `json:"provider"`
	BaseURL  string `json:"baseURL,omitempty"`
	Model    string `json:"model,omitempty"`
	HasKey   bool   `json:"hasKey"`
	KeyHint  string `json:"keyHint,omitempty"` // "…abcd"
}

type BYOKStatus struct {
	CloudLLM KeyStatus `json:"cloudLLM"`
	PixelArt KeyStatus `json:"pixelArt"`
}

// BYOKUpdate changes one provider. A nil Key keeps the stored key; an empty
// string removes it.
type BYOKUpdate struct {
	Target   string  `json:"target"` // "cloudLLM" | "pixelArt"
	Provider string  `json:"provider"`
	BaseURL  string  `json:"baseURL,omitempty"`
	Model    string  `json:"model,omitempty"`
	Key      *string `json:"key,omitempty"`
}

type KeyStore struct {
	mu   sync.Mutex
	path string
}

func NewKeyStore(path string) *KeyStore { return &KeyStore{path: path} }

// Load returns the stored keys (zero value when nothing is saved).
func (s *KeyStore) Load() (BYOK, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.loadLocked()
}

func (s *KeyStore) loadLocked() (BYOK, error) {
	var cfg BYOK
	data, err := os.ReadFile(s.path)
	if errors.Is(err, os.ErrNotExist) {
		return cfg, nil
	}
	if err != nil {
		return cfg, err
	}
	return cfg, json.Unmarshal(data, &cfg)
}

// Status returns the masked view for the UI.
func (s *KeyStore) Status() (BYOKStatus, error) {
	cfg, err := s.Load()
	return BYOKStatus{
		CloudLLM: KeyStatus{Provider: cfg.CloudLLM.Provider, BaseURL: cfg.CloudLLM.BaseURL, Model: cfg.CloudLLM.Model, HasKey: cfg.CloudLLM.Key != "", KeyHint: keyHint(cfg.CloudLLM.Key)},
		PixelArt: KeyStatus{Provider: cfg.PixelArt.Provider, HasKey: cfg.PixelArt.Key != "", KeyHint: keyHint(cfg.PixelArt.Key)},
	}, err
}

func keyHint(key string) string {
	if len(key) < 8 {
		if key == "" {
			return ""
		}
		return "…"
	}
	return "…" + key[len(key)-4:]
}

// Update validates and saves one provider's settings.
func (s *KeyStore) Update(u BYOKUpdate) (BYOKStatus, error) {
	s.mu.Lock()
	cfg, err := s.loadLocked()
	if err == nil {
		err = applyUpdate(&cfg, u)
	}
	if err == nil {
		err = s.saveLocked(cfg)
	}
	s.mu.Unlock()
	if err != nil {
		return BYOKStatus{}, err
	}
	return s.Status()
}

func applyUpdate(cfg *BYOK, u BYOKUpdate) error {
	key := func(current string) string {
		if u.Key == nil {
			return current
		}
		return strings.TrimSpace(*u.Key)
	}
	switch u.Target {
	case "cloudLLM":
		if _, ok := cloudPresets[u.Provider]; !ok && u.Provider != "" {
			return fmt.Errorf("unknown cloud LLM provider %q", u.Provider)
		}
		next := CloudLLMConfig{Provider: u.Provider, Model: strings.TrimSpace(u.Model), Key: key(cfg.CloudLLM.Key)}
		if u.Provider == "custom" {
			base, err := validateBaseURL(u.BaseURL)
			if err != nil {
				return err
			}
			next.BaseURL = base
		}
		cfg.CloudLLM = next
	case "pixelArt":
		if u.Provider != "" && !pixelArtProviders[u.Provider] {
			return fmt.Errorf("unknown pixel-art provider %q", u.Provider)
		}
		cfg.PixelArt = PixelArtConfig{Provider: u.Provider, Key: key(cfg.PixelArt.Key)}
	default:
		return fmt.Errorf("unknown BYOK target %q", u.Target)
	}
	return nil
}

// validateBaseURL requires HTTPS so a key never travels in clear text,
// except to a server on this machine.
func validateBaseURL(raw string) (string, error) {
	u, err := url.Parse(strings.TrimRight(strings.TrimSpace(raw), "/"))
	if err != nil || u.Host == "" {
		return "", fmt.Errorf("enter the provider's base URL, e.g. https://host/v1")
	}
	host := u.Hostname()
	loopback := host == "localhost" || host == "127.0.0.1" || host == "::1"
	if u.Scheme != "https" && !(u.Scheme == "http" && loopback) {
		return "", fmt.Errorf("the base URL must use https (http is allowed only for localhost)")
	}
	return u.String(), nil
}

func (s *KeyStore) saveLocked(cfg BYOK) error {
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(s.path, data, 0o600)
}

// ErrNoCloudLLM means no cloud fallback is configured.
var ErrNoCloudLLM = errors.New("no cloud LLM key configured")

// chatEndpoint resolves the provider's chat URL and model.
func (c CloudLLMConfig) chatEndpoint() (string, string, error) {
	preset, ok := cloudPresets[c.Provider]
	if !ok || c.Key == "" {
		return "", "", ErrNoCloudLLM
	}
	chatURL, model := preset.chatURL, preset.model
	if c.Provider == "custom" {
		chatURL = c.BaseURL + "/chat/completions"
	}
	if c.Model != "" {
		model = c.Model
	}
	if model == "" {
		return "", "", fmt.Errorf("set a model name for the custom provider")
	}
	return chatURL, model, nil
}

var cloudClient = &http.Client{Timeout: 30 * time.Second}

// CloudCompletion asks the configured cloud provider for the same mood JSON
// the local model returns; feed the result to ParseModelPalette.
func CloudCompletion(ctx context.Context, cfg CloudLLMConfig, prompt string, light bool) (string, error) {
	chatURL, model, err := cfg.chatEndpoint()
	if err != nil {
		return "", err
	}
	prompt, err = validatePrompt(prompt)
	if err != nil {
		return "", err
	}
	return infer(ctx, cloudClient, chatURL, model, cfg.Key, prompt, light)
}

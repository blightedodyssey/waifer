package sources

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"

	"aether/internal/githubsource"
)

// fakeInternet serves every feed's API from one local server and counts hits.
func fakeInternet(t *testing.T) (*httptest.Server, *atomic.Int32) {
	t.Helper()
	var hits atomic.Int32
	mux := http.NewServeMux()
	mux.HandleFunc("/wallhaven/search", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		if r.URL.Query().Get("apikey") != "" {
			t.Error("keyless feed sent an API key")
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"data": []map[string]any{
			{"id": "abc123", "path": "https://w.wallhaven.cc/full/ab/wallhaven-abc123.jpg",
				"thumbs": map[string]string{"small": "https://th.wallhaven.cc/small/ab/abc123.jpg"}, "colors": []string{"#0066cc"}},
		}})
	})
	mux.HandleFunc("/colorapi/scheme", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode(map[string]any{"colors": []map[string]any{
			{"hex": map[string]string{"value": "#112233"}}, {"hex": map[string]string{"value": "#445566"}},
		}})
	})
	mux.HandleFunc("/repos/", func(w http.ResponseWriter, r *http.Request) {
		hits.Add(1)
		_ = json.NewEncoder(w).Encode([]map[string]any{
			{"name": "nord", "path": "themes/nord", "type": "dir", "html_url": "https://github.com/basecamp/omarchy/tree/master/themes/nord"},
			{"name": "a.png", "path": "images/a.png", "type": "file", "download_url": "https://raw.githubusercontent.com/x/y/main/images/a.png", "size": 10},
		})
	})
	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	oldWallhaven, oldColor, oldGitHub := wallhavenAPI, theColorAPI, newGitHubClient
	wallhavenAPI, theColorAPI = server.URL+"/wallhaven", server.URL+"/colorapi"
	target, _ := url.Parse(server.URL)
	newGitHubClient = func(*http.Client) *githubsource.Client {
		return githubsource.NewClientWithHTTP(&http.Client{Transport: rewriteHost{target}})
	}
	t.Cleanup(func() { wallhavenAPI, theColorAPI, newGitHubClient = oldWallhaven, oldColor, oldGitHub })
	return server, &hits
}

type rewriteHost struct{ to *url.URL }

func (r rewriteHost) RoundTrip(req *http.Request) (*http.Response, error) {
	req = req.Clone(req.Context())
	req.URL.Scheme, req.URL.Host = r.to.Scheme, r.to.Host
	return http.DefaultTransport.RoundTrip(req)
}

func TestFeedsStayOffAndOfflineUntilOptedIn(t *testing.T) {
	_, hits := fakeInternet(t)
	r := NewRegistry(filepath.Join(t.TempDir(), "sources.json"), nil)
	for _, s := range r.List() {
		if s.Enabled {
			t.Fatalf("%s is on by default", s.ID)
		}
	}
	r.SyncEnabled(context.Background(), Hints{Accent: "#0066cc"})
	if _, err := r.Sync(context.Background(), "wallhaven-public", Hints{}); !errors.Is(err, ErrDisabled) {
		t.Fatalf("sync of a disabled feed: err = %v", err)
	}
	if hits.Load() != 0 {
		t.Fatalf("%d network requests with every feed off", hits.Load())
	}
}

func TestOptInSyncsImmediatelyAndPersists(t *testing.T) {
	_, hits := fakeInternet(t)
	path := filepath.Join(t.TempDir(), "sources.json")
	r := NewRegistry(path, nil)

	status, err := r.SetEnabled(context.Background(), "wallhaven-public", true, Hints{Accent: "#0a64c8"})
	if err != nil || !status.Enabled || len(status.Items) != 1 || status.Items[0].ID != "abc123" {
		t.Fatalf("status = %+v, err = %v", status, err)
	}
	if !strings.Contains(status.Detail, "#0066cc") {
		t.Errorf("accent not hue-matched to a wallhaven color: %q", status.Detail)
	}
	if hits.Load() != 1 {
		t.Fatalf("hits = %d, want 1 immediate sync", hits.Load())
	}

	reloaded := NewRegistry(path, nil)
	var on []string
	for _, s := range reloaded.List() {
		if s.Enabled {
			on = append(on, s.ID)
		}
	}
	if len(on) != 1 || on[0] != "wallhaven-public" {
		t.Fatalf("persisted opt-ins = %v", on)
	}

	if _, err := reloaded.SetEnabled(context.Background(), "wallhaven-public", false, Hints{}); err != nil {
		t.Fatal(err)
	}
	if NewRegistry(path, nil).List()[0].Enabled {
		t.Fatal("opt-out not persisted")
	}
}

func TestHarmonyAndGitHubFeeds(t *testing.T) {
	fakeInternet(t)
	r := NewRegistry(filepath.Join(t.TempDir(), "sources.json"), nil)
	harmony, err := r.SetEnabled(context.Background(), "color-harmony", true, Hints{Accent: "#7aa2f7"})
	if err != nil || len(harmony.Items) != 3 || harmony.Items[0].Colors[0] != "#112233" {
		t.Fatalf("harmony = %+v, err = %v", harmony, err)
	}
	packs, err := r.SetEnabled(context.Background(), "github-packs", true, Hints{})
	if err != nil || len(packs.Items) == 0 {
		t.Fatalf("packs = %+v, err = %v", packs, err)
	}
}

func TestComfyUIBridgeDetectsLocalServer(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		_, _ = w.Write([]byte(`{"system":{"comfyui_version":"0.3.40"}}`))
	}))
	defer server.Close()
	old := comfyUIURL
	comfyUIURL = server.URL
	defer func() { comfyUIURL = old }()

	r := NewRegistry(filepath.Join(t.TempDir(), "sources.json"), nil)
	status, err := r.SetEnabled(context.Background(), "comfyui-local", true, Hints{})
	if err != nil || len(status.Items) != 1 || !strings.Contains(status.Detail, "0.3.40") {
		t.Fatalf("status = %+v, err = %v", status, err)
	}

	server.Close()
	status, err = r.Sync(context.Background(), "comfyui-local", Hints{})
	if err != nil || len(status.Items) != 0 || !strings.Contains(status.Detail, "Not running") {
		t.Fatalf("stopped server: status = %+v, err = %v", status, err)
	}
}

package sources

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"aether/internal/githubsource"
)

// Endpoints are package variables so tests can point feeds at a local server.
var (
	wallhavenAPI = "https://wallhaven.cc/api/v1"
	theColorAPI  = "https://www.thecolorapi.com"
	colormindAPI = "http://colormind.io/api/"
	comfyUIURL   = "http://127.0.0.1:8188"
	// newGitHubClient builds the githubsource client used for packs.
	newGitHubClient = func(*http.Client) *githubsource.Client { return githubsource.NewClient() }
)

// CuratedPacks are the open-source repositories the GitHub feed syncs.
var CuratedPacks = []struct{ Name, URL string }{
	{"Omarchy theme packs", "https://github.com/basecamp/omarchy/tree/master/themes"},
	{"Aesthetic wallpapers", "https://github.com/D3Ext/aesthetic-wallpapers/tree/main/images"},
}

func builtinFeeds() []feedDef {
	return []feedDef{
		{Feed{ID: "wallhaven-public", Name: "Wallhaven public feed",
			Description: "Top-rated SFW wallpapers matched to your accent hue. Public API, no key.",
			Hosts:       []string{"wallhaven.cc"}}, fetchWallhaven},
		{Feed{ID: "github-packs", Name: "Curated GitHub packs",
			Description: "Open-source Omarchy theme packs and wallpaper collections from GitHub.",
			Hosts:       []string{"api.github.com", "raw.githubusercontent.com"}}, fetchGitHubPacks},
		{Feed{ID: "color-harmony", Name: "Color harmony feed",
			Description: "Analogous, complementary and triadic schemes around your accent (TheColorAPI, Colormind fallback). Only the accent hex is sent.",
			Hosts:       []string{"www.thecolorapi.com", "colormind.io"}}, fetchHarmony},
		{Feed{ID: "comfyui-local", Name: "Local ComfyUI bridge",
			Description: "Detects a ComfyUI / Stable Diffusion server on 127.0.0.1:8188 for offline generation. Never leaves this PC.",
			Hosts:       []string{"127.0.0.1:8188"}, Local: true}, fetchComfyUI},
	}
}

func getJSON(ctx context.Context, client *http.Client, rawURL string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, rawURL, nil)
	if err != nil {
		return err
	}
	req.Header.Set("User-Agent", "Waifer")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("%s returned HTTP %d", req.URL.Host, resp.StatusCode)
	}
	return json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out)
}

// wallhavenColors is the fixed set the public search accepts for colors=.
var wallhavenColors = []string{
	"660000", "990000", "cc0000", "cc3333", "ea4c88", "993399", "663399", "333399",
	"0066cc", "0099cc", "66cccc", "77cc33", "669900", "336600", "666600", "999900",
	"cccc33", "ffff00", "ffcc33", "ff9900", "ff6600", "cc6633", "996633", "663300",
	"000000", "999999", "cccccc", "ffffff", "424153",
}

func rgb(hex string) (r, g, b float64, ok bool) {
	hex = strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(hex) != 6 {
		return 0, 0, 0, false
	}
	v, err := strconv.ParseUint(hex, 16, 32)
	if err != nil {
		return 0, 0, 0, false
	}
	return float64(v >> 16 & 255), float64(v >> 8 & 255), float64(v & 255), true
}

// nearestWallhavenColor maps any accent to the closest allowed search color.
func nearestWallhavenColor(accent string) string {
	r, g, b, ok := rgb(accent)
	if !ok {
		return ""
	}
	best, bestDist := "", math.MaxFloat64
	for _, c := range wallhavenColors {
		cr, cg, cb, _ := rgb(c)
		if d := (r-cr)*(r-cr) + (g-cg)*(g-cg) + (b-cb)*(b-cb); d < bestDist {
			best, bestDist = c, d
		}
	}
	return best
}

func fetchWallhaven(ctx context.Context, client *http.Client, hints Hints) (result, error) {
	q := url.Values{"sorting": {"toplist"}, "purity": {"100"}, "categories": {"111"}}
	color := nearestWallhavenColor(hints.Accent)
	if color != "" {
		q.Set("colors", color)
	}
	var body struct {
		Data []struct {
			ID     string            `json:"id"`
			URL    string            `json:"url"`
			Path   string            `json:"path"`
			Colors []string          `json:"colors"`
			Thumbs map[string]string `json:"thumbs"`
		} `json:"data"`
	}
	if err := getJSON(ctx, client, wallhavenAPI+"/search?"+q.Encode(), &body); err != nil {
		return result{}, err
	}
	items := make([]Item, 0, min(len(body.Data), 24))
	for _, w := range body.Data[:min(len(body.Data), 24)] {
		items = append(items, Item{ID: w.ID, Title: "wallhaven " + w.ID, URL: w.Path, Thumb: w.Thumbs["small"], Colors: w.Colors})
	}
	detail := fmt.Sprintf("%d top wallpapers", len(items))
	if color != "" {
		detail += " near #" + color
	}
	return result{items: items, detail: detail}, nil
}

func fetchGitHubPacks(ctx context.Context, client *http.Client, _ Hints) (result, error) {
	gh := newGitHubClient(client)
	var items []Item
	var errs []error
	for _, pack := range CuratedPacks {
		if ctx.Err() != nil {
			return result{items: items}, ctx.Err()
		}
		listing, err := gh.ListImages(pack.URL)
		if err != nil {
			errs = append(errs, fmt.Errorf("%s: %w", pack.Name, err))
			continue
		}
		for _, entry := range listing.Items {
			link := entry.URL
			if entry.Type == "dir" {
				link = entry.HTMLURL
			}
			items = append(items, Item{ID: entry.Path, Title: pack.Name + " / " + entry.Name, URL: link})
		}
	}
	detail := fmt.Sprintf("%d entries from %d packs", len(items), len(CuratedPacks)-len(errs))
	return result{items: items, detail: detail}, errors.Join(errs...)
}

func fetchHarmony(ctx context.Context, client *http.Client, hints Hints) (result, error) {
	accent := strings.TrimPrefix(hints.Accent, "#")
	if _, _, _, ok := rgb(accent); !ok {
		accent = "7aa2f7"
	}
	var items []Item
	var lastErr error
	for _, mode := range []string{"analogic", "complement", "triad"} {
		var body struct {
			Colors []struct {
				Hex struct {
					Value string `json:"value"`
				} `json:"hex"`
			} `json:"colors"`
		}
		q := url.Values{"hex": {accent}, "mode": {mode}, "count": {"5"}, "format": {"json"}}
		if err := getJSON(ctx, client, theColorAPI+"/scheme?"+q.Encode(), &body); err != nil {
			lastErr = err
			continue
		}
		colors := make([]string, 0, len(body.Colors))
		for _, c := range body.Colors {
			colors = append(colors, strings.ToLower(c.Hex.Value))
		}
		items = append(items, Item{ID: mode, Title: mode, Colors: colors})
	}
	if len(items) > 0 {
		return result{items: items, detail: "TheColorAPI schemes around #" + accent}, nil
	}
	colors, err := colormind(ctx, client, accent)
	if err != nil {
		return result{}, errors.Join(lastErr, err)
	}
	return result{items: []Item{{ID: "colormind", Title: "colormind", Colors: colors}}, detail: "Colormind palette around #" + accent}, nil
}

func colormind(ctx context.Context, client *http.Client, accent string) ([]string, error) {
	r, g, b, _ := rgb(accent)
	payload, _ := json.Marshal(map[string]any{"model": "default", "input": []any{[]int{int(r), int(g), int(b)}, "N", "N", "N", "N"}})
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, colormindAPI, bytes.NewReader(payload))
	if err != nil {
		return nil, err
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	var body struct {
		Result [][3]int `json:"result"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&body); err != nil || len(body.Result) == 0 {
		return nil, fmt.Errorf("colormind returned no palette")
	}
	colors := make([]string, len(body.Result))
	for i, c := range body.Result {
		colors[i] = fmt.Sprintf("#%02x%02x%02x", c[0], c[1], c[2])
	}
	return colors, nil
}

// loopbackClient talks only to this machine; the public client refuses
// private addresses by design.
var loopbackClient = &http.Client{Timeout: 2 * time.Second}

func fetchComfyUI(ctx context.Context, _ *http.Client, _ Hints) (result, error) {
	var body struct {
		System struct {
			Version string `json:"comfyui_version"`
		} `json:"system"`
	}
	if err := getJSON(ctx, loopbackClient, comfyUIURL+"/system_stats", &body); err != nil {
		return result{detail: "Not running on 127.0.0.1:8188"}, nil
	}
	detail := "ComfyUI is running on 127.0.0.1:8188"
	if body.System.Version != "" {
		detail += " (v" + body.System.Version + ")"
	}
	return result{items: []Item{{ID: "comfyui", Title: "ComfyUI", URL: comfyUIURL}}, detail: detail}, nil
}

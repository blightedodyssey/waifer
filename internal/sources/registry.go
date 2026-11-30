// Package sources is Waifer's Tier 1 registry of keyless, opt-in feeds:
// public wallpaper, palette and color-harmony sources plus a local ComfyUI
// bridge. Every feed is off until the user turns it on, and nothing goes
// over the network for a feed that is off. Turning a feed on syncs it
// immediately; enabled feeds sync again at startup.
package sources

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// Feed describes one opt-in source.
type Feed struct {
	ID          string `json:"id"`
	Name        string `json:"name"`
	Description string `json:"description"`
	// Hosts lists every host the feed contacts, shown before opting in.
	Hosts []string `json:"hosts"`
	// Local feeds only talk to this machine (loopback).
	Local bool `json:"local"`
}

// Item is one result from a feed: a wallpaper, a pack or a palette.
type Item struct {
	ID     string   `json:"id,omitempty"`
	Title  string   `json:"title"`
	URL    string   `json:"url,omitempty"`
	Thumb  string   `json:"thumb,omitempty"`
	Colors []string `json:"colors,omitempty"`
}

// Status is a feed plus its opt-in state and last sync result.
type Status struct {
	Feed
	Enabled  bool   `json:"enabled"`
	LastSync int64  `json:"lastSync,omitempty"` // unix ms
	Detail   string `json:"detail,omitempty"`
	Error    string `json:"error,omitempty"`
	Items    []Item `json:"items,omitempty"`
}

// Hints carries what a feed may tailor its results to.
type Hints struct {
	Accent string // active palette accent, e.g. "#7aa2f7"
}

type result struct {
	items  []Item
	detail string
}

type fetchFunc func(ctx context.Context, client *http.Client, hints Hints) (result, error)

type feedDef struct {
	Feed
	fetch fetchFunc
}

// ErrDisabled is returned when syncing a feed the user has not opted into.
var ErrDisabled = errors.New("feed is turned off")

// Registry holds the feeds, the persisted opt-in flags and sync results.
type Registry struct {
	mu      sync.Mutex
	path    string
	client  *http.Client
	feeds   []feedDef
	enabled map[string]bool
	status  map[string]Status
}

type persisted struct {
	Enabled map[string]bool `json:"enabled"`
}

// NewRegistry loads opt-in flags from path (missing file: everything off).
// client may be nil for a default client with a 15 s timeout.
func NewRegistry(path string, client *http.Client) *Registry {
	if client == nil {
		client = &http.Client{Timeout: 15 * time.Second}
	}
	r := &Registry{path: path, client: client, feeds: builtinFeeds(), enabled: map[string]bool{}, status: map[string]Status{}}
	if data, err := os.ReadFile(path); err == nil {
		var p persisted
		if json.Unmarshal(data, &p) == nil && p.Enabled != nil {
			for _, f := range r.feeds {
				r.enabled[f.ID] = p.Enabled[f.ID]
			}
		}
	}
	return r
}

// List returns every feed with its state, in registry order.
func (r *Registry) List() []Status {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]Status, 0, len(r.feeds))
	for _, f := range r.feeds {
		out = append(out, r.statusLocked(f))
	}
	return out
}

func (r *Registry) statusLocked(f feedDef) Status {
	s, ok := r.status[f.ID]
	if !ok {
		s = Status{Feed: f.Feed}
	}
	s.Enabled = r.enabled[f.ID]
	return s
}

func (r *Registry) find(id string) (feedDef, bool) {
	for _, f := range r.feeds {
		if f.ID == id {
			return f, true
		}
	}
	return feedDef{}, false
}

// SetEnabled persists the opt-in flag. Turning a feed on syncs it right away;
// turning it off drops its cached results.
func (r *Registry) SetEnabled(ctx context.Context, id string, on bool, hints Hints) (Status, error) {
	f, ok := r.find(id)
	if !ok {
		return Status{}, fmt.Errorf("unknown feed %q", id)
	}
	r.mu.Lock()
	r.enabled[id] = on
	if !on {
		delete(r.status, id)
	}
	err := r.saveLocked()
	s := r.statusLocked(f)
	r.mu.Unlock()
	if err != nil {
		return s, err
	}
	if !on {
		return s, nil
	}
	return r.Sync(ctx, id, hints)
}

// Sync fetches one enabled feed. A fetch error is recorded in the status and
// also returned.
func (r *Registry) Sync(ctx context.Context, id string, hints Hints) (Status, error) {
	f, ok := r.find(id)
	if !ok {
		return Status{}, fmt.Errorf("unknown feed %q", id)
	}
	r.mu.Lock()
	on := r.enabled[id]
	r.mu.Unlock()
	if !on {
		return Status{Feed: f.Feed}, ErrDisabled
	}
	res, err := f.fetch(ctx, r.client, hints)
	s := Status{Feed: f.Feed, Enabled: true, LastSync: time.Now().UnixMilli(), Items: res.items, Detail: res.detail}
	if err != nil {
		s.Error = err.Error()
	}
	r.mu.Lock()
	if r.enabled[id] { // not turned off while fetching
		r.status[id] = s
	}
	r.mu.Unlock()
	return s, err
}

// SyncEnabled syncs every enabled feed concurrently; errors stay in status.
func (r *Registry) SyncEnabled(ctx context.Context, hints Hints) {
	var wg sync.WaitGroup
	for _, s := range r.List() {
		if s.Enabled {
			wg.Go(func() { _, _ = r.Sync(ctx, s.ID, hints) })
		}
	}
	wg.Wait()
}

func (r *Registry) saveLocked() error {
	data, err := json.MarshalIndent(persisted{Enabled: r.enabled}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(r.path, data, 0o644)
}

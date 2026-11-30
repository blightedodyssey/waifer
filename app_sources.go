package main

import (
	"context"
	"path/filepath"
	"sync"
	"time"

	"aether/internal/copilot"
	"aether/internal/platform"
	"aether/internal/sources"
	"aether/internal/wallpaper"
)

// Tier 1 keyless feeds live in sources.json and Tier 2 BYOK keys in
// byok.json, both under the Waifer config dir. They are separate from
// settings.json, which the frontend rewrites wholesale.
var (
	sourcesOnce     sync.Once
	sourcesRegistry *sources.Registry
	byokStore       *copilot.KeyStore
)

func sourceStores() (*sources.Registry, *copilot.KeyStore) {
	sourcesOnce.Do(func() {
		dir := platform.ConfigDir()
		client := wallpaper.NewPublicHTTPClient()
		client.Timeout = 15 * time.Second
		sourcesRegistry = sources.NewRegistry(filepath.Join(dir, "sources.json"), client)
		byokStore = copilot.NewKeyStore(filepath.Join(dir, "byok.json"))
	})
	return sourcesRegistry, byokStore
}

func (a *App) sourceHints() sources.Hints {
	vars := a.ComputeVariables(a.state.Palette[:], a.state.ExtendedColors, a.state.LightMode)
	return sources.Hints{Accent: vars["accent"]}
}

func (a *App) sourcesCtx(timeout time.Duration) (context.Context, context.CancelFunc) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithTimeout(ctx, timeout)
}

// ListSourceFeeds returns the keyless opt-in feeds with their state.
func (a *App) ListSourceFeeds() []sources.Status {
	registry, _ := sourceStores()
	return registry.List()
}

// SetSourceFeedEnabled opts a feed in or out; opting in syncs it at once.
// A sync error is reported in the returned status, not as a failure.
func (a *App) SetSourceFeedEnabled(id string, enabled bool) (sources.Status, error) {
	registry, _ := sourceStores()
	ctx, cancel := a.sourcesCtx(30 * time.Second)
	defer cancel()
	status, err := registry.SetEnabled(ctx, id, enabled, a.sourceHints())
	if status.Error != "" {
		err = nil
	}
	return status, err
}

// SyncSourceFeed re-fetches one enabled feed.
func (a *App) SyncSourceFeed(id string) (sources.Status, error) {
	registry, _ := sourceStores()
	ctx, cancel := a.sourcesCtx(30 * time.Second)
	defer cancel()
	status, err := registry.Sync(ctx, id, a.sourceHints())
	if status.Error != "" {
		err = nil
	}
	return status, err
}

// syncEnabledSourcesInBackground refreshes opted-in feeds after startup.
// Feeds that are off make no network requests.
func (a *App) syncEnabledSourcesInBackground() {
	hints := a.sourceHints() // read editor state before leaving this goroutine
	go func() {
		registry, _ := sourceStores()
		ctx, cancel := a.sourcesCtx(60 * time.Second)
		defer cancel()
		registry.SyncEnabled(ctx, hints)
	}()
}

// GetBYOKStatus returns the masked BYOK configuration (never the keys).
func (a *App) GetBYOKStatus() (copilot.BYOKStatus, error) {
	_, store := sourceStores()
	return store.Status()
}

// SaveBYOK updates one BYOK provider; see copilot.BYOKUpdate.
func (a *App) SaveBYOK(update copilot.BYOKUpdate) (copilot.BYOKStatus, error) {
	_, store := sourceStores()
	return store.Update(update)
}

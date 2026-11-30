package main

import (
	"os"
	"path/filepath"
	"sync"

	"aether/internal/repackager"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

var repackagerMu sync.Mutex

type WebUIPackageRequest repackager.Request

func (a *App) repackagerStore() (repackager.Store, error) {
	return repackager.DefaultStore(func(message string) {
		if a.ctx != nil {
			wailsrt.EventsEmit(a.ctx, "repackager:log", message)
		}
	})
}

func (a *App) PackageWebUI(req WebUIPackageRequest) (*repackager.App, error) {
	repackagerMu.Lock()
	defer repackagerMu.Unlock()
	store, err := a.repackagerStore()
	if err != nil {
		return nil, err
	}
	app, err := store.Package(repackager.Request(req))
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (a *App) ListPackagedApps() ([]repackager.App, error) {
	repackagerMu.Lock()
	defer repackagerMu.Unlock()
	store, err := a.repackagerStore()
	if err != nil {
		return nil, err
	}
	return store.List()
}

func (a *App) RebuildPackagedApp(slug string) (*repackager.App, error) {
	repackagerMu.Lock()
	defer repackagerMu.Unlock()
	store, err := a.repackagerStore()
	if err != nil {
		return nil, err
	}
	app, err := store.Rebuild(slug)
	if err != nil {
		return nil, err
	}
	return &app, nil
}

func (a *App) DeletePackagedApp(slug string) error {
	repackagerMu.Lock()
	defer repackagerMu.Unlock()
	store, err := a.repackagerStore()
	if err != nil {
		return err
	}
	return store.Remove(slug)
}

func (a *App) LaunchPackagedApp(slug string) error {
	repackagerMu.Lock()
	defer repackagerMu.Unlock()
	store, err := a.repackagerStore()
	if err != nil {
		return err
	}
	app, err := store.Get(slug)
	if err != nil {
		return err
	}
	return repackager.Launch(app.ExePath)
}

func (a *App) OpenPackagedAppsFolder() error {
	store, err := a.repackagerStore()
	if err != nil {
		return err
	}
	folder := store.AppsFolder()
	if err := os.MkdirAll(folder, 0700); err != nil {
		return err
	}
	return a.OpenFolderInExplorer(folder)
}

func (a *App) OpenPackagedAppFolder(slug string) error {
	store, err := a.repackagerStore()
	if err != nil {
		return err
	}
	app, err := store.Get(slug)
	if err != nil {
		return err
	}
	return a.OpenFolderInExplorer(filepath.Dir(app.ExePath))
}

func (a *App) PickWebUIIcon() (string, error) {
	return a.openFileDialog(wailsrt.OpenDialogOptions{
		Title:   "Choose a Windows icon",
		Filters: []wailsrt.FileFilter{{DisplayName: "Windows icons (*.ico)", Pattern: "*.ico"}},
	})
}

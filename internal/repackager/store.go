package repackager

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type Store struct {
	Root     string
	Launcher string
	Log      func(string)
}

func DefaultStore(log func(string)) (Store, error) {
	cache, err := os.UserCacheDir()
	if err != nil {
		return Store{}, err
	}
	exe, err := os.Executable()
	if err != nil {
		return Store{}, err
	}
	exeDir := filepath.Dir(exe)
	launcher := filepath.Join(exeDir, "runtime", "waifer-webui.exe")
	if _, err := os.Stat(launcher); errors.Is(err, os.ErrNotExist) {
		sibling := filepath.Join(exeDir, "waifer-webui.exe")
		if _, err := os.Stat(sibling); err == nil {
			launcher = sibling
		}
	}
	return Store{Root: filepath.Join(cache, "Waifer"), Launcher: launcher, Log: log}, nil
}

func (s Store) AppsFolder() string { return filepath.Join(s.Root, "Apps") }

func (s Store) report(message string) {
	if s.Log != nil {
		s.Log(message)
	}
}

func (s Store) Package(req Request) (App, error) {
	app, err := req.clean()
	if err != nil {
		return App{}, err
	}
	if app.Command != "" {
		if info, err := os.Stat(app.Command); err != nil || !info.Mode().IsRegular() {
			return App{}, errors.New("the local start executable is unavailable")
		}
		if info, err := os.Stat(app.WorkDir); err != nil || !info.IsDir() {
			return App{}, errors.New("the local start working directory is unavailable")
		}
	}
	if err := os.MkdirAll(s.AppsFolder(), 0700); err != nil {
		return App{}, err
	}
	dir := filepath.Join(s.AppsFolder(), app.Slug)
	if err = os.Mkdir(dir, 0700); err != nil {
		if errors.Is(err, os.ErrExist) {
			return App{}, errors.New("an app with that name already exists")
		}
		return App{}, err
	}
	app.ExePath = filepath.Join(dir, app.Name+".exe")
	if err := s.writeLauncher(app); err != nil {
		return App{}, errors.Join(err, os.Remove(dir))
	}
	if app.DesktopShortcut {
		s.report("Creating the Desktop shortcut")
		if err := createShortcut(app); err != nil {
			return App{}, errors.Join(err, os.Remove(app.ExePath), os.Remove(dir))
		}
	}
	s.report("Packaged " + app.Name)
	return app, nil
}

func (s Store) writeLauncher(app App) error {
	source, err := os.Open(s.Launcher)
	if err != nil {
		return fmt.Errorf("open the Waifer WebUI launcher from the release runtime folder: %w", err)
	}
	defer source.Close()
	dir := filepath.Dir(app.ExePath)
	dst, err := os.CreateTemp(dir, ".launcher-*.exe")
	if err != nil {
		return err
	}
	tempPath := dst.Name()
	defer os.Remove(tempPath)
	s.report("Preparing the standalone launcher")
	_, copyErr := io.Copy(dst, source)
	if err := errors.Join(copyErr, dst.Close()); err != nil {
		return err
	}
	if app.IconPath != "" {
		s.report("Embedding the custom icon")
		if err := setLauncherIcon(tempPath, app.IconPath); err != nil {
			return err
		}
	}
	dst, err = os.OpenFile(tempPath, os.O_WRONLY|os.O_APPEND, 0)
	if err != nil {
		return err
	}
	configErr := appendConfig(dst, app)
	if err := errors.Join(configErr, dst.Close()); err != nil {
		return err
	}
	if err := os.Rename(tempPath, app.ExePath); err != nil {
		return fmt.Errorf("publish launcher (close the packaged app before rebuilding): %w", err)
	}
	return nil
}

func (s Store) Get(slug string) (App, error) {
	if slug == "" || strings.Trim(slugRuns.ReplaceAllString(strings.ToLower(slug), "-"), "-") != slug {
		return App{}, errors.New("invalid packaged app identifier")
	}
	dir := filepath.Join(s.AppsFolder(), slug)
	info, err := os.Lstat(dir)
	if err != nil {
		return App{}, err
	}
	if !info.IsDir() || info.Mode()&os.ModeSymlink != 0 {
		return App{}, errors.New("invalid packaged app directory")
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		return App{}, err
	}
	for _, entry := range entries {
		if !entry.Type().IsRegular() || !strings.EqualFold(filepath.Ext(entry.Name()), ".exe") {
			continue
		}
		app, err := ReadEmbeddedApp(filepath.Join(dir, entry.Name()))
		if err == nil && app.Slug == slug && entry.Name() == app.Name+".exe" {
			return app, nil
		}
	}
	return App{}, fmt.Errorf("packaged app %q was not found", slug)
}

func (s Store) List() ([]App, error) {
	result := []App{}
	entries, err := os.ReadDir(s.AppsFolder())
	if errors.Is(err, os.ErrNotExist) {
		return result, nil
	}
	if err != nil {
		return nil, err
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		app, err := s.Get(entry.Name())
		if err == nil {
			result = append(result, app)
		}
	}
	return result, nil
}

func (s Store) Rebuild(slug string) (App, error) {
	app, err := s.Get(slug)
	if err != nil {
		return App{}, err
	}
	if err = s.writeLauncher(app); err != nil {
		return App{}, err
	}
	s.report("Rebuilt " + app.Name)
	return app, nil
}

func (s Store) Remove(slug string) error {
	app, err := s.Get(slug)
	if err != nil {
		return err
	}
	if err = os.Remove(app.ExePath); err != nil {
		return err
	}
	dirErr := os.Remove(filepath.Dir(app.ExePath))
	if app.DesktopShortcut {
		return errors.Join(dirErr, removeShortcut(app))
	}
	return dirErr
}

//go:build !windows

package repackager

import "errors"

func Launch(string) error                  { return errWindowsOnly }
func createShortcut(App) error             { return errWindowsOnly }
func removeShortcut(App) error             { return errWindowsOnly }
func setLauncherIcon(string, string) error { return errWindowsOnly }

var errWindowsOnly = errors.New("packaged WebUI apps require Windows")

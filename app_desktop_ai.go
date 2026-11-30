package main

import "aether/internal/winsys"

// windowsOnlyApps are templates whose apps only exist as Windows targets.
var windowsOnlyApps = map[string]bool{"claude-desktop": true, "chatgpt-desktop": true}

// SetupDesktopAIApps makes ChatGPT Desktop expose a loopback-only debug port
// on its next launch, so Apply can restyle it live. Claude Desktop is
// chrome-only and needs no setup. It returns one line per step done.
func (a *App) SetupDesktopAIApps() ([]string, error) {
	return winsys.SetupDesktopAIDebugPorts()
}

// RemoveDesktopAIAppsSetup undoes SetupDesktopAIApps.
func (a *App) RemoveDesktopAIAppsSetup() ([]string, error) {
	return winsys.RemoveDesktopAIDebugPorts()
}

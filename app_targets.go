package main

import (
	"fmt"
	"slices"

	"aether/internal/winsys"

	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

// ScanSystemTargets reports every known target across the seven categories
// with whether it is installed on this PC. Onboarding and Settings use it to
// pre-select installed apps.
func (a *App) ScanSystemTargets() []winsys.TargetInfo {
	return winsys.ScanSystemTargets()
}

// SetTargetGroup turns every installed, themable target in one category on
// or off in settings.json and tells the frontend to reload its settings. It
// backs the MCP set_target_group tool. It returns the switch keys it set.
func (a *App) SetTargetGroup(category string, enabled bool) ([]string, error) {
	if !slices.Contains(winsys.TargetCategories, category) {
		return nil, fmt.Errorf("unknown target category %q", category)
	}
	config := readConfigJSON("settings.json")
	if config == nil {
		config = map[string]interface{}{}
	}
	keys := applyTargetGroup(config, winsys.ScanSystemTargets(), category, enabled)
	if err := writeConfigJSON("settings.json", config); err != nil {
		return nil, err
	}
	if a.ctx != nil {
		wailsrt.EventsEmit(a.ctx, "settings-changed", nil)
	}
	return keys, nil
}

// applyTargetGroup sets includedApps[key] for the category's installed,
// supported targets (shared "via" switches once) and leaves the rest alone.
func applyTargetGroup(config map[string]interface{}, targets []winsys.TargetInfo, category string, enabled bool) []string {
	included, _ := config["includedApps"].(map[string]interface{})
	if included == nil {
		included = map[string]interface{}{}
	}
	var keys []string
	for _, t := range targets {
		if t.Category != category || !t.Installed || !t.Supported {
			continue
		}
		key := t.ID
		if t.Via != "" {
			key = t.Via
		}
		if !slices.Contains(keys, key) {
			keys = append(keys, key)
			included[key] = enabled
		}
	}
	config["includedApps"] = included
	return keys
}

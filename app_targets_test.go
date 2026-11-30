package main

import (
	"slices"
	"testing"

	"aether/internal/winsys"
)

func TestApplyTargetGroupSetsInstalledSupportedTargetsOnce(t *testing.T) {
	config := map[string]interface{}{"includedApps": map[string]interface{}{"zed": true, "chrome": false}}
	targets := []winsys.TargetInfo{
		{ID: "browser", Category: "browsers", Installed: true, Supported: true},
		{ID: "chrome", Category: "browsers", Installed: true, Supported: true, Via: "browser"},
		{ID: "zen", Category: "browsers", Installed: true, Supported: false},
		{ID: "claude-web", Category: "browsers", Installed: false, Supported: true},
		{ID: "zed", Category: "editors", Installed: true, Supported: true},
	}
	keys := applyTargetGroup(config, targets, "browsers", false)
	if !slices.Equal(keys, []string{"browser"}) {
		t.Fatalf("keys = %v", keys)
	}
	included := config["includedApps"].(map[string]interface{})
	if included["browser"] != false || included["zed"] != true || included["chrome"] != false {
		t.Fatalf("includedApps = %v", included)
	}
	if _, touched := included["zen"]; touched {
		t.Fatal("detected-only target was switched")
	}
}

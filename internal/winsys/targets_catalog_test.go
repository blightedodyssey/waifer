package winsys

import (
	"slices"
	"strings"
	"testing"
)

func TestCatalogCoversSevenCategoriesWithUniqueIDs(t *testing.T) {
	seen := map[string]bool{}
	perCategory := map[string]int{}
	for _, target := range CatalogTargets() {
		if seen[target.ID] {
			t.Fatalf("duplicate target id %q", target.ID)
		}
		seen[target.ID] = true
		if !slices.Contains(TargetCategories, target.Category) {
			t.Fatalf("%s has unknown category %q", target.ID, target.Category)
		}
		switch target.Mode {
		case ModeTemplate, ModeDWMChrome, ModeWebExtension, ModeCDP:
		default:
			t.Fatalf("%s has unknown mode %q", target.ID, target.Mode)
		}
		if target.Via != "" && !slices.ContainsFunc(targetCatalog, func(s targetSpec) bool { return s.id == target.Via }) {
			t.Fatalf("%s is themed via unknown target %q", target.ID, target.Via)
		}
		perCategory[target.Category]++
	}
	if len(seen) < 80 {
		t.Fatalf("catalog has %d targets, want at least 80", len(seen))
	}
	for _, category := range TargetCategories {
		if perCategory[category] == 0 {
			t.Fatalf("category %q is empty", category)
		}
	}
}

func TestCatalogKeepsDetectTargetsAndDesktopAIModes(t *testing.T) {
	byID := map[string]TargetInfo{}
	for _, target := range CatalogTargets() {
		byID[target.ID] = target
	}
	for _, name := range detectTargetNames {
		if strings.HasPrefix(name, "win11-") || name == "windhawk" || name == "discord" {
			continue // Windhawk stylers are retired; Discord is the vencord target.
		}
		if _, ok := byID[name]; !ok {
			t.Errorf("Detect() target %q is missing from the catalog", name)
		}
	}
	if got := byID["claude-desktop"].Mode; got != ModeDWMChrome {
		t.Errorf("claude-desktop mode = %q, want dwm-chrome only", got)
	}
	if got := byID["claude-web"].Mode; got != ModeWebExtension {
		t.Errorf("claude-web mode = %q, want web-extension", got)
	}
	if got := byID["chatgpt-desktop"].Mode; got != ModeCDP {
		t.Errorf("chatgpt-desktop mode = %q, want cdp", got)
	}
}

func TestEveryPaletteRendererHasASupportedCatalogEntry(t *testing.T) {
	ids := PaletteFileTargetIDs()
	if len(ids) != len(paletteRenderers) {
		t.Fatalf("%d renderers but only %d match catalog ids", len(paletteRenderers), len(ids))
	}
	vars := map[string]string{"background": "#101010", "foreground": "#eeeeee", "accent": "#ff00aa", "red": "#ff0000"}
	for _, id := range ids {
		for _, file := range paletteRenderers[id](pal{vars: vars}) {
			if !strings.Contains(file.content, waiferMarker) && !file.cssBlock {
				t.Errorf("%s: %s lacks the Waifer marker", id, file.path)
			}
			lower := strings.ToLower(file.content)
			if !strings.Contains(lower, "ff00aa") && !strings.Contains(lower, "255,0,170") {
				t.Errorf("%s: %s does not use the accent", id, file.path)
			}
		}
	}
}

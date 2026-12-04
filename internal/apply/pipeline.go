// Package apply is the single seam every "apply a theme to the desktop" path
// crosses. It concentrates the invariant that has no home today: validate the
// state, snapshot the user's config, then drive the writer. Callers build a
// *theme.ThemeState from their own source (a palette request, a blueprint, a
// pending web import) and cross this one-method interface.
package apply

import (
	"fmt"
	"log"
	"os"

	"aether/internal/color"
	"aether/internal/snapshot"
	"aether/internal/theme"
)

// Applier is the dependency the pipeline drives. *theme.Writer satisfies it in
// production; tests substitute a fake. Two adapters (real writer, in-memory
// fake) are what justify this seam.
type Applier interface {
	ApplyTheme(state *theme.ThemeState, settings theme.Settings) (*theme.ApplyResult, error)
}

// Request is everything the pipeline needs. State is already assembled by the
// caller; the pipeline never reaches back into request/blueprint/import types.
type Request struct {
	State    *theme.ThemeState
	Settings theme.Settings
	Label    string // snapshot label: "apply", "blueprint:<name>", "import"
	Snapshot bool   // capture a rollback snapshot before mutating the desktop
}

// Result carries the writer's result plus the snapshot id captured ("" when
// Snapshot was false or the capture failed non-fatally).
type Result struct {
	Apply    *theme.ApplyResult
	Snapshot string
}

// Pipeline is the deep module: one interface, the whole apply skeleton inside.
type Pipeline struct {
	writer  Applier
	capture func(label string) (string, error) // internal seam: real snapshot.Capture in prod, fake in tests
}

// New wires the production adapters: the real theme writer and snapshot.Capture.
func New(w *theme.Writer) *Pipeline {
	return &Pipeline{writer: w, capture: snapshot.Capture}
}

// Apply validates the state, optionally captures a rollback snapshot, then
// generates and applies the theme. Validation is not optional and not the
// caller's job: no path can mutate the desktop without passing through here.
func (p *Pipeline) Apply(req Request) (Result, error) {
	if req.State == nil {
		return Result{}, fmt.Errorf("apply: theme state is nil")
	}
	if err := validateState(req.State); err != nil {
		return Result{}, err
	}

	label := req.Label
	if label == "" {
		label = "apply"
	}

	var res Result
	if req.Snapshot {
		id, err := p.capture(label)
		if err != nil {
			// A failed snapshot must not block the apply (matches prior behaviour),
			// but it is logged so the missing rollback point is visible.
			log.Printf("[apply] snapshot warning: %v", err)
		} else {
			res.Snapshot = id
		}
	}

	applied, err := p.writer.ApplyTheme(req.State, req.Settings)
	if err != nil {
		return res, err
	}
	res.Apply = applied
	return res, nil
}

// validateState is the single home for palette + wallpaper validation.
func validateState(state *theme.ThemeState) error {
	for i := 0; i < 16; i++ {
		if !color.IsHexColor(state.Palette[i]) {
			return fmt.Errorf("palette color %d (%q) is not a valid hex color", i, state.Palette[i])
		}
	}
	if state.WallpaperPath != "" {
		info, err := os.Stat(state.WallpaperPath)
		if err != nil {
			return fmt.Errorf("wallpaper %q is not accessible: %w", state.WallpaperPath, err)
		}
		if !info.Mode().IsRegular() {
			return fmt.Errorf("wallpaper %q is not a regular file", state.WallpaperPath)
		}
	}
	return nil
}
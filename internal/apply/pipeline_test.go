package apply

import (
	"errors"
	"testing"

	"aether/internal/theme"
)

// fakeApplier is the test adapter at the Applier seam: it records the call and
// returns a canned result, so Apply is exercised without touching the desktop.
type fakeApplier struct {
	calls int
	state *theme.ThemeState
	err   error
}

func (f *fakeApplier) ApplyTheme(state *theme.ThemeState, _ theme.Settings) (*theme.ApplyResult, error) {
	f.calls++
	f.state = state
	if f.err != nil {
		return nil, f.err
	}
	return &theme.ApplyResult{Success: true}, nil
}

func validState() *theme.ThemeState {
	s := theme.NewThemeState()
	var pal [16]string
	for i := range pal {
		pal[i] = "#112233"
	}
	s.SetPalette(pal)
	return s
}

func pipelineWith(a Applier, capture func(string) (string, error)) *Pipeline {
	return &Pipeline{writer: a, capture: capture}
}

func TestApplyRejectsInvalidPaletteBeforeSnapshot(t *testing.T) {
	a := &fakeApplier{}
	captured := false
	p := pipelineWith(a, func(string) (string, error) { captured = true; return "", nil })

	state := validState()
	state.Palette[0] = "not-a-hex"

	res, err := p.Apply(Request{State: state, Snapshot: true})
	if err == nil {
		t.Fatal("expected validation error for invalid palette")
	}
	if a.calls != 0 {
		t.Fatalf("applier called %d times; want 0 (validation must precede apply)", a.calls)
	}
	if captured {
		t.Fatal("snapshot captured despite invalid state")
	}
	if res.Apply != nil || res.Snapshot != "" {
		t.Fatalf("result = %+v; want zero value", res)
	}
}

func TestApplyRejectsMissingWallpaper(t *testing.T) {
	a := &fakeApplier{}
	p := pipelineWith(a, func(string) (string, error) { return "snap", nil })

	state := validState()
	state.WallpaperPath = t.TempDir() + "\\does-not-exist.png"

	if _, err := p.Apply(Request{State: state, Snapshot: true}); err == nil {
		t.Fatal("expected error for missing wallpaper")
	}
	if a.calls != 0 {
		t.Fatalf("applier called %d times; want 0", a.calls)
	}
}

func TestApplySnapshotsThenApplies(t *testing.T) {
	a := &fakeApplier{}
	var order []string
	p := pipelineWith(a, func(label string) (string, error) {
		order = append(order, "snapshot:"+label)
		return "snap-1", nil
	})

	res, err := p.Apply(Request{State: validState(), Label: "blueprint:midnight", Snapshot: true})
	if err != nil {
		t.Fatal(err)
	}
	if a.calls != 1 {
		t.Fatalf("applier calls = %d; want 1", a.calls)
	}
	if res.Snapshot != "snap-1" {
		t.Errorf("Snapshot = %q; want snap-1", res.Snapshot)
	}
	if res.Apply == nil || !res.Apply.Success {
		t.Errorf("Apply = %+v; want success", res.Apply)
	}
	if len(order) != 1 || order[0] != "snapshot:blueprint:midnight" {
		t.Errorf("capture order = %v; want snapshot before apply with label", order)
	}
}

func TestApplySkipsSnapshotWhenDisabled(t *testing.T) {
	a := &fakeApplier{}
	captured := false
	p := pipelineWith(a, func(string) (string, error) { captured = true; return "x", nil })

	res, err := p.Apply(Request{State: validState(), Snapshot: false})
	if err != nil {
		t.Fatal(err)
	}
	if captured {
		t.Fatal("capture called though Snapshot=false")
	}
	if res.Snapshot != "" {
		t.Errorf("Snapshot = %q; want empty", res.Snapshot)
	}
	if a.calls != 1 {
		t.Fatalf("applier calls = %d; want 1", a.calls)
	}
}

func TestApplyDefaultsLabel(t *testing.T) {
	a := &fakeApplier{}
	gotLabel := ""
	p := pipelineWith(a, func(label string) (string, error) { gotLabel = label; return "s", nil })

	if _, err := p.Apply(Request{State: validState(), Snapshot: true}); err != nil {
		t.Fatal(err)
	}
	if gotLabel != "apply" {
		t.Errorf("label = %q; want default apply", gotLabel)
	}
}

func TestApplyContinuesWhenSnapshotFails(t *testing.T) {
	a := &fakeApplier{}
	p := pipelineWith(a, func(string) (string, error) { return "", errors.New("disk full") })

	res, err := p.Apply(Request{State: validState(), Snapshot: true})
	if err != nil {
		t.Fatalf("snapshot failure must not block apply: %v", err)
	}
	if a.calls != 1 {
		t.Fatalf("applier calls = %d; want 1", a.calls)
	}
	if res.Snapshot != "" {
		t.Errorf("Snapshot = %q; want empty on failure", res.Snapshot)
	}
}

func TestApplyPropagatesApplierError(t *testing.T) {
	wantErr := errors.New("render failed")
	a := &fakeApplier{err: wantErr}
	p := pipelineWith(a, func(string) (string, error) { return "snap", nil })

	res, err := p.Apply(Request{State: validState(), Snapshot: true})
	if !errors.Is(err, wantErr) {
		t.Fatalf("err = %v; want %v", err, wantErr)
	}
	if res.Apply != nil {
		t.Errorf("Apply = %+v; want nil on error", res.Apply)
	}
	if res.Snapshot != "snap" {
		t.Errorf("Snapshot = %q; want snap (captured before the failed apply)", res.Snapshot)
	}
}
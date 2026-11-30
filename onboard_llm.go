package main

import (
	"context"

	"aether/internal/copilot"
)

// GenerateMoodPalette creates an editor palette without starting a subprocess.
func (a *App) GenerateMoodPalette(prompt string, lightMode bool) (copilot.Palette, error) {
	return copilot.Generate(prompt, lightMode)
}

// RefineMoodPalette asks the local model for a second palette.
func (a *App) RefineMoodPalette(prompt string, lightMode bool) (copilot.Palette, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	completion, err := a.paletteRuntime.Completion(ctx, prompt, lightMode)
	if err != nil {
		// Low-VRAM fallback: a BYOK cloud provider, only when the user set one.
		cloud, cloudErr := a.cloudCompletion(ctx, prompt, lightMode)
		if cloudErr != nil {
			return copilot.Palette{}, err
		}
		completion = cloud
	}
	return importModelPalette(completion, prompt, lightMode)
}

// GetPaletteRuntimeStatus reports whether model refinement is available.
func (a *App) GetPaletteRuntimeStatus() copilot.RuntimeStatus {
	return a.paletteRuntime.Status()
}

// DownloadPaletteModel installs the optional runtime and model for a slim build.
func (a *App) DownloadPaletteModel() (copilot.RuntimeStatus, error) {
	ctx := a.ctx
	if ctx == nil {
		ctx = context.Background()
	}
	return a.paletteRuntime.Download(ctx)
}

// ClosePaletteRuntime ends the on-demand Windows runtime during shutdown.
func (a *App) ClosePaletteRuntime() {
	a.paletteRuntime.Close()
}

// cloudCompletion asks the user's BYOK cloud LLM, if one is configured.
func (a *App) cloudCompletion(ctx context.Context, prompt string, lightMode bool) (string, error) {
	_, store := sourceStores()
	cfg, err := store.Load()
	if err != nil {
		return "", err
	}
	return copilot.CloudCompletion(ctx, cfg.CloudLLM, prompt, lightMode)
}

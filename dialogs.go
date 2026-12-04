package main

import (
	wailsrt "github.com/wailsapp/wails/v2/pkg/runtime"
)

func (a *App) openFileDialog(opts wailsrt.OpenDialogOptions) (string, error) {
	return wailsrt.OpenFileDialog(a.ctx, opts)
}

func (a *App) openDirectoryDialog(opts wailsrt.OpenDialogOptions) (string, error) {
	return wailsrt.OpenDirectoryDialog(a.ctx, opts)
}

func (a *App) saveFileDialog(opts wailsrt.SaveDialogOptions) (string, error) {
	return wailsrt.SaveFileDialog(a.ctx, opts)
}
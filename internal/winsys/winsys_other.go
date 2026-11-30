//go:build !windows

package winsys

// Detect reports no Windows-only integrations on other platforms. Callers use
// the same key set everywhere; missing targets are skipped silently.
func Detect() map[string]bool {
	result := make(map[string]bool, len(detectTargetNames))
	for _, name := range detectTargetNames {
		result[name] = false
	}
	return result
}

// Apply is a no-op outside Windows; the platform's native appliers handle it.
func Apply(opts Options) (Result, error) { return Result{}, nil }

// SetWallpaper is a no-op outside Windows.
func SetWallpaper(path string) error { return nil }

// Restore is a no-op outside Windows.
func Restore() error { return nil }

// IsSupported reports whether the Windows integration is compiled in.
func IsSupported() bool { return false }

// SetupDesktopAIDebugPorts is Windows-only.
func SetupDesktopAIDebugPorts() ([]string, error) { return nil, ErrUnsupported }

// RemoveDesktopAIDebugPorts is Windows-only.
func RemoveDesktopAIDebugPorts() ([]string, error) { return nil, ErrUnsupported }

// ScanSystemTargets lists the catalog with nothing installed: every target
// in it is a Windows integration.
func ScanSystemTargets() []TargetInfo {
	targets := CatalogTargets()
	for i := range targets {
		targets[i].Installed = false
	}
	return targets
}

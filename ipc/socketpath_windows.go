//go:build windows

package ipc

import (
	"os"
	"path/filepath"
)

// DefaultSocketPath returns the path for the Waifer IPC socket. On Windows
// it lives in the per-user temp folder: AF_UNIX socket files created under
// %APPDATA% or %LOCALAPPDATA% can be unreadable ("The file cannot be
// accessed by the system"), which broke stat, chmod, connect and cleanup.
func DefaultSocketPath() string {
	return filepath.Join(os.TempDir(), "waifer", "aether.sock")
}

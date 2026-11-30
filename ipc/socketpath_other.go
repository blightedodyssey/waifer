//go:build !windows

package ipc

import (
	"path/filepath"

	"aether/internal/platform"
)

// DefaultSocketPath returns the path for the Aether IPC socket.
func DefaultSocketPath() string {
	return filepath.Join(platform.ConfigDir(), "aether.sock")
}

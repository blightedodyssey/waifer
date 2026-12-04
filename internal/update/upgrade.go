package update

import (
	"context"
	"fmt"
	"io"

	"aether/internal/platform"
)

// Upgrade installs the latest GitHub release. Waifer ships as a standalone
// Windows .exe with no self-installer, so this re-registers the waifer:// URL
// handler and points the user at the release to download. The update-available
// check itself lives in Check (cross-platform).
func Upgrade(ctx context.Context, release Release, stdout, stderr io.Writer) error {
	if err := ManagedUpgradeError(); err != nil {
		return err
	}
	if !release.UpdateAvailable {
		fmt.Fprintf(stdout, "Waifer %s is already up to date.\n", release.CurrentVersion)
		return nil
	}
	if err := platform.EnsureURLHandler(ctx); err != nil {
		fmt.Fprintf(stderr, "Warning: could not re-register waifer:// handler: %v\n", err)
	}
	fmt.Fprintf(stdout, "Waifer %s is available. Download it from %s and replace the current executable.\n", release.LatestVersion, release.ReleaseURL)
	return nil
}

// OpenUpgradeTerminal re-registers the waifer:// handler. Windows has no
// terminal-based package installer, so there is no terminal to open; the
// executable argument is kept for call-site compatibility.
func OpenUpgradeTerminal(_ string) error {
	if err := ManagedUpgradeError(); err != nil {
		return err
	}
	return platform.EnsureURLHandler(context.Background())
}
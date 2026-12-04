package update

import "fmt"

// packageUpdateCommand is set at build time with
// -ldflags "-X aether/internal/update.packageUpdateCommand=<command>".
// It overrides the runtime package detection.
var packageUpdateCommand string

// UpdateCommand returns the command that updates a package-managed Waifer.
// It returns "" when Waifer updates itself (the default on Windows, where the
// app is a standalone .exe rather than a package-manager-managed binary).
func UpdateCommand() string {
	return packageUpdateCommand
}

// ManagedUpgradeError returns an error when a package manager owns Waifer,
// because a self-upgrade would overwrite a file that the package owns.
func ManagedUpgradeError() error {
	command := UpdateCommand()
	if command == "" {
		return nil
	}
	return fmt.Errorf("waifer is managed by your package manager. To update it, run: %s", command)
}
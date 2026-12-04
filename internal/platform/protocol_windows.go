//go:build windows

package platform

import (
	"context"
	"fmt"
	"os"

	"golang.org/x/sys/windows/registry"
)

// urlSchemes are the URL schemes Waifer registers itself as the handler for.
// "waifer" is the current scheme; "aether" is kept so links minted by the
// upstream Linux app keep working after the rebrand.
var urlSchemes = []string{"waifer", "aether"}

// EnsureURLHandler registers Waifer as the current user's handler for waifer://
// (and legacy aether://) URLs. It writes the per-user HKCU\Software\Classes tree,
// so no elevation is required, and is idempotent: the command value is only
// rewritten when it differs, which keeps startup cheap.
func EnsureURLHandler(_ context.Context) error {
	executable, err := os.Executable()
	if err != nil {
		return fmt.Errorf("locate Waifer executable: %w", err)
	}
	command := urlHandlerCommand(executable)
	for _, scheme := range urlSchemes {
		if err := ensureSchemeHandler(scheme, executable, command); err != nil {
			return err
		}
	}
	return nil
}

// urlHandlerCommand builds the shell\open\command value. The URL is passed as
// %1 so Windows substitutes the clicked link; the executable path is quoted so
// spaces in the install path survive.
func urlHandlerCommand(executable string) string {
	return fmt.Sprintf(`"%s" --handle-url "%%1"`, executable)
}

// ensureSchemeHandler writes the three values that make <scheme> a URL protocol:
// an empty "URL Protocol" marker, a DefaultIcon, and the open command.
func ensureSchemeHandler(scheme, executable, command string) error {
	root := `Software\Classes\` + scheme

	// "URL Protocol" marks the key as a URL protocol; its value is intentionally
	// empty (Windows only checks for the value's presence). The default value is a
	// human-readable protocol description shown in some shell UI.
	protoKey, _, err := registry.CreateKey(registry.CURRENT_USER, root, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create %s registry key: %w", root, err)
	}
	defer protoKey.Close()
	if err := protoKey.SetStringValue("", "URL:Waifer Protocol"); err != nil {
		return fmt.Errorf("set %s default: %w", scheme, err)
	}
	if err := protoKey.SetStringValue("URL Protocol", ""); err != nil {
		return fmt.Errorf("set %s URL Protocol: %w", scheme, err)
	}

	iconKey, _, err := registry.CreateKey(registry.CURRENT_USER, root+`\DefaultIcon`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create %s DefaultIcon: %w", scheme, err)
	}
	defer iconKey.Close()
	if err := iconKey.SetStringValue("", executable+",0"); err != nil {
		return fmt.Errorf("set %s DefaultIcon: %w", scheme, err)
	}

	cmdKey, _, err := registry.CreateKey(registry.CURRENT_USER, root+`\shell\open\command`, registry.SET_VALUE)
	if err != nil {
		return fmt.Errorf("create %s command key: %w", scheme, err)
	}
	defer cmdKey.Close()
	if current, _, getErr := cmdKey.GetStringValue(""); getErr == nil && current == command {
		return nil
	}
	if err := cmdKey.SetStringValue("", command); err != nil {
		return fmt.Errorf("set %s command: %w", scheme, err)
	}
	return nil
}
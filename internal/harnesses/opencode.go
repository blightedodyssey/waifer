package harnesses

import (
	"fmt"
	"os"

	"aether/internal/opencode"
)

func detectOpenCode() (string, bool) {
	configDir := opencode.ConfigDir()
	if _, err := os.Stat(configDir); err == nil {
		return configDir, true
	}
	return "", false
}

func applyOpenCode(vars map[string]string) ([]string, []string) {
	configDir := opencode.ConfigDir()
	if _, err := os.Stat(configDir); os.IsNotExist(err) {
		return nil, nil
	}

	// Native OpenCode V2 theme + hot-reload slot injection. The injector
	// rotates the active slot name in cli.json and debounces rapid Live-mode
	// updates. All writes are atomic and other cli.json settings are preserved.
	result, err := opencode.Default().Apply(vars)
	if err != nil {
		return nil, []string{fmt.Sprintf("opencode V2 theme injection: %v", err)}
	}
	return result.Applied, nil
}

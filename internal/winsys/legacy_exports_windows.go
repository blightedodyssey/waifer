package winsys

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"aether/internal/platform"
)

// writeLegacyWaiferExports maintains the standalone files used by existing
// consumers. The individual integration owns writes to app configurations.
func writeLegacyWaiferExports(opts Options) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	vars := opts.Variables
	var css strings.Builder
	css.WriteString(":root {\n")
	for _, entry := range []struct{ token, role string }{
		{"bg", "background"}, {"surface", "lighter_bg"}, {"fg", "foreground"}, {"accent", "accent"},
		{"red", "red"}, {"green", "green"}, {"yellow", "yellow"}, {"blue", "blue"},
		{"purple", "magenta"}, {"cyan", "cyan"},
	} {
		fmt.Fprintf(&css, "  --waifer-%s: %s;\n", entry.token, vars[entry.role])
	}
	css.WriteString("}\n")
	var errs []error
	if err := platform.WriteGeneratedText(filepath.Join(home, ".waifer", "theme.css"), css.String()); err != nil {
		errs = append(errs, err)
	}

	tokens := map[string]string{
		"bg": vars["background"], "surface": vars["lighter_bg"], "fg": vars["foreground"], "accent": vars["accent"],
		"red": vars["red"], "green": vars["green"], "yellow": vars["yellow"], "blue": vars["blue"],
		"purple": vars["magenta"], "cyan": vars["cyan"],
	}
	if opts.IncludeOpencode {
		path := filepath.Join(home, ".config", "opencode", "themes", "waifer.json")
		if err := platform.WriteJSON(path, openCodeTheme(tokens, vars)); err != nil {
			errs = append(errs, err)
		}
	}
	if opts.IncludeHermes {
		tokens["background"], tokens["foreground"] = tokens["bg"], tokens["fg"]
		delete(tokens, "bg")
		delete(tokens, "fg")
		for _, dir := range []string{filepath.Join(home, ".hermes"), filepath.Join(appDataDir(), "hermes")} {
			if info, err := os.Stat(dir); err == nil && info.IsDir() {
				if err := platform.WriteJSON(filepath.Join(dir, "waifer-theme.json"), tokens); err != nil {
					errs = append(errs, err)
				}
			}
		}
	}
	return errors.Join(errs...)
}

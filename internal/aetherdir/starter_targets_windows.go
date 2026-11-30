//go:build windows

package aetherdir

import (
	"os"
	"path/filepath"
	"strings"
)

const starterExampleDir = `%LOCALAPPDATA%\Waifer\current\examples`

var legacyStarterTargets = map[string]string{
	"alacritty-aether.toml.tpl":        `%APPDATA%\alacritty\aether-colors.toml`,
	"vscode-settings-aether.json.tpl":  `%APPDATA%\Code\User\settings.json`,
	"yasb-aether-colors.css.tpl":       `%USERPROFILE%\.config\yasb\aether-colors.css`,
	"glazewm-aether-colors.yaml.tpl":   `%USERPROFILE%\.glzr\glazewm\aether-colors.yaml`,
	"opencode-aether-theme.json.tpl":   `%USERPROFILE%\.config\opencode\themes\aether.json`,
	"hermes-aether-dashboard.yaml.tpl": `%USERPROFILE%\.hermes\dashboard-themes\aether.yaml`,
	"pi-aether-theme.json.tpl":         `%USERPROFILE%\.pi\agent\themes\aether.json`,
	"jan-aether-theme.css.tpl":         `%USERPROFILE%\jan\themes\aether-theme.css`,
	"aider-aether-colors.yml.tpl":      `%USERPROFILE%\.aider.conf.yml`,
}

// A legacy starter may still be present in an upgraded installation. Redirect
// its old live destination at render time without rewriting the user's template.
func starterTemplateTarget(srcPath, target string) string {
	name := strings.ToLower(filepath.Base(srcPath))
	legacy, ok := legacyStarterTargets[name]
	if !ok || !sameTemplatePath(target, ExpandEnvVars(legacy)) {
		return target
	}
	name = strings.TrimSuffix(name, ".tpl")
	if strings.HasSuffix(name, ".json") {
		name += "c"
	}
	return filepath.Join(CurrentDir(), "examples", name)
}

func sameTemplatePath(first, second string) bool {
	return strings.EqualFold(filepath.Clean(first), filepath.Clean(second))
}

func editorOrAiderSettingsTarget(path string) bool {
	if roaming := os.Getenv("APPDATA"); roaming != "" {
		for _, editor := range []string{"Code", "Cursor"} {
			if sameTemplatePath(path, filepath.Join(roaming, editor, "User", "settings.json")) {
				return true
			}
		}
	}
	home := os.Getenv("USERPROFILE")
	return home != "" && sameTemplatePath(path, filepath.Join(home, ".aider.conf.yml"))
}

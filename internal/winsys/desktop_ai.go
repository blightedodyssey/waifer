package winsys

// Desktop AI apps get DWM window chrome on every Apply. ChatGPT Desktop also
// gets a live stylesheet pushed over a loopback-only CDP debug port, fixed so
// the one-time setup helper and Apply always agree. Claude Desktop is
// chrome-only; claude.ai in Chrome is themed by the Claude Web target.
const ChatGPTDesktopCDPPort = 9334

type desktopAITarget struct {
	// name is the Waifer target key and the stem of its rendered stylesheet
	// (<ThemeDir>/<name>.css).
	name  string
	label string
	// exes are the process image names that own the app's windows.
	exes []string
	// cdpPort is the debug port for live CSS; 0 means chrome-only.
	cdpPort int
	// alias is the Store package's app-execution alias under
	// %LOCALAPPDATA%\Microsoft\WindowsApps; classicExe, when set, is a
	// non-Store install relative to %LOCALAPPDATA%.
	alias      string
	classicExe string
}

var (
	claudeDesktopTarget = desktopAITarget{
		name: "claude-desktop", label: "Claude Desktop",
		exes:  []string{"claude.exe"},
		alias: "claude-desktop.exe", classicExe: `AnthropicClaude\claude.exe`,
	}
	chatGPTDesktopTarget = desktopAITarget{
		name: "chatgpt-desktop", label: "ChatGPT Desktop",
		exes: []string{"ChatGPT.exe"}, cdpPort: ChatGPTDesktopCDPPort,
		alias: "chatgpt-desktop.exe",
	}
)

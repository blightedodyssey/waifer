package platform

import (
	"bytes"
	"fmt"
	"os"
	"os/exec"
	"strings"
)

// RunSync executes a command synchronously and returns its combined stdout.
// LD_PRELOAD is stripped from the environment to prevent layer-shell conflicts.
func RunSync(name string, args ...string) (string, error) {
	return RunSyncEnv(nil, name, args...)
}

// RunSyncEnv executes a command with additional environment values and returns
// its combined output. Values in extraEnv replace inherited values.
func RunSyncEnv(extraEnv map[string]string, name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	cmd.Env = mergeEnv(filteredEnv(), extraEnv)

	var output bytes.Buffer
	cmd.Stdout = &output
	cmd.Stderr = &output

	if err := cmd.Run(); err != nil {
		message := strings.TrimSpace(output.String())
		if message != "" {
			return output.String(), fmt.Errorf("%s: %w", message, err)
		}
		return output.String(), err
	}
	return output.String(), nil
}

// RunAsync starts a command detached in the background and returns immediately.
// LD_PRELOAD is stripped from the environment to prevent layer-shell conflicts.
func RunAsync(name string, args ...string) error {
	cmd := exec.Command(name, args...)
	cmd.Env = filteredEnv()

	// Detach: discard all stdio so the child doesn't hold our fds.
	cmd.Stdin = nil
	cmd.Stdout = nil
	cmd.Stderr = nil

	return cmd.Start()
}

// CommandExists reports whether name resolves to an executable in PATH.
func CommandExists(name string) bool {
	_, err := exec.LookPath(name)
	return err == nil
}

// filteredEnv returns a copy of the current environment with LD_PRELOAD removed.
func filteredEnv() []string {
	env := os.Environ()
	filtered := make([]string, 0, len(env))
	for _, v := range env {
		if strings.HasPrefix(v, "LD_PRELOAD=") {
			continue
		}
		filtered = append(filtered, v)
	}
	return filtered
}

func mergeEnv(env []string, extra map[string]string) []string {
	if len(extra) == 0 {
		return env
	}

	merged := make([]string, 0, len(env)+len(extra))
	for _, value := range env {
		key, _, _ := strings.Cut(value, "=")
		if _, replaced := extra[key]; !replaced {
			merged = append(merged, value)
		}
	}
	for key, value := range extra {
		merged = append(merged, key+"="+value)
	}
	return merged
}

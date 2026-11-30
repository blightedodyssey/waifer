//go:build !windows

package copilot

import "fmt"

func supportedRuntime() bool { return false }

func launchChild(string, []string, string) (childProcess, error) {
	return childProcess{}, fmt.Errorf("the local palette runtime requires Windows amd64")
}

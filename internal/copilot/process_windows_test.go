package copilot

import (
	"context"
	"fmt"
	"os"
	"testing"
	"time"
)

func TestJobClosesHiddenChild(t *testing.T) {
	executable, err := os.Executable()
	if err != nil {
		t.Fatal(err)
	}
	child, err := launchChild(executable, []string{"-test.run=^TestChildFixture$"}, "waifer-job-fixture")
	if err != nil {
		t.Fatal(err)
	}
	defer child.stop()
	addresses := make(chan string, 1)
	go readStartupAddress(child.output, addresses)
	ctx, cancel := context.WithTimeout(context.Background(), 6*time.Second)
	defer cancel()
	if _, err := waitForAddress(ctx, child.done, addresses); err != nil {
		t.Fatal(err)
	}
	child.stop()
	select {
	case <-child.done:
	case <-ctx.Done():
		t.Fatal("closing the Windows job did not terminate the child")
	}
}

func TestChildFixture(t *testing.T) {
	if os.Getenv("LLAMA_API_KEY") != "waifer-job-fixture" {
		t.Skip("subprocess fixture")
	}
	fmt.Fprintln(os.Stderr, "listening on http://127.0.0.1:6161")
	time.Sleep(20 * time.Second)
}

func TestLocalModelRuntime(t *testing.T) {
	if os.Getenv("WAIFER_TEST_RUNTIME") != "1" {
		t.Skip("requires the bundled Windows runtime and model")
	}
	runtime := &Runtime{}
	defer runtime.Close()
	var previous Palette
	for _, prompt := range []string{"storm over a river", "desert dusk"} {
		output, err := runtime.Completion(context.Background(), prompt, false)
		if err != nil {
			t.Fatalf("%q: %v", prompt, err)
		}
		palette, err := ParseModelPalette(output, prompt, false)
		if err != nil {
			t.Fatalf("%q: %v", prompt, err)
		}
		if palette.Colors == previous.Colors {
			t.Fatalf("%q returned the previous prompt's palette", prompt)
		}
		t.Logf("%q: background %s, accent %s", prompt, palette.Colors[0], palette.ExtendedColors["accent"])
		previous = palette
	}
}

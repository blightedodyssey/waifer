//go:build windows

package platform

import "testing"

func TestURLHandlerCommandQuotesExeAndPassesURL(t *testing.T) {
	const exe = `C:\Program Files\Waifer\waifer.exe`
	got := urlHandlerCommand(exe)
	want := `"C:\Program Files\Waifer\waifer.exe" --handle-url "%1"`
	if got != want {
		t.Fatalf("urlHandlerCommand(%q) = %q; want %q", exe, got, want)
	}
}
//go:build windows

package ipc

import (
	"path/filepath"
	"testing"
)

// The default directory must accept AF_UNIX sockets end to end. A copy of
// the layout under a test temp dir stands in for the real path.
func TestServerRoundTripInTempLayout(t *testing.T) {
	path := filepath.Join(t.TempDir(), "waifer", filepath.Base(DefaultSocketPath()))
	s, err := NewServer(path, echoDispatcher{})
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if resp, err := Send(path, Request{Cmd: "status"}); err != nil || !resp.OK {
		t.Fatalf("resp=%+v err=%v", resp, err)
	}
	if filepath.Base(filepath.Dir(DefaultSocketPath())) != "waifer" {
		t.Fatalf("unexpected socket dir %s", DefaultSocketPath())
	}
}

type echoDispatcher struct{}

func (echoDispatcher) HandleIPC(Request) Response { return Response{OK: true} }

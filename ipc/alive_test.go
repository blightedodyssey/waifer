package ipc

import (
	"os"
	"testing"
)

func TestProcessAlive(t *testing.T) {
	if !processAlive(os.Getpid()) {
		t.Fatal("own process reported dead")
	}
	if processAlive(0x7ffffff0) {
		t.Fatal("nonexistent pid reported alive")
	}
}

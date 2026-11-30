package repackager

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestPackageAndRebuildKeepStandaloneConfig(t *testing.T) {
	root := t.TempDir()
	launcher := filepath.Join(root, "launcher.exe")
	if err := os.WriteFile(launcher, []byte("MZ launcher"), 0600); err != nil {
		t.Fatal(err)
	}
	store := Store{Root: filepath.Join(root, "waifer"), Launcher: launcher}
	app, err := store.Package(Request{Name: "My Web App", URL: "http://127.0.0.1:18123/"})
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := ReadEmbeddedApp(app.ExePath)
	if err != nil || parsed.Slug != "my-web-app" || parsed.URL != app.URL {
		t.Fatalf("embedded config = %+v, error = %v", parsed, err)
	}
	listed, err := store.List()
	if err != nil || len(listed) != 1 || listed[0].Name != app.Name {
		t.Fatalf("listed apps = %+v, error = %v", listed, err)
	}
	before, err := os.ReadFile(app.ExePath)
	if err != nil {
		t.Fatal(err)
	}
	store.Launcher = filepath.Join(root, "missing.exe")
	if _, err := store.Rebuild(app.Slug); err == nil {
		t.Fatal("rebuild succeeded without a launcher")
	}
	after, err := os.ReadFile(app.ExePath)
	if err != nil || !bytes.Equal(after, before) {
		t.Fatalf("failed rebuild changed the executable: %v", err)
	}
	if err := store.Remove(app.Slug); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(app.ExePath); !os.IsNotExist(err) {
		t.Fatalf("removed executable still exists: %v", err)
	}
}

func TestPackagedNavigationRequiresExactOrigin(t *testing.T) {
	origin := "https://web.example:443/start"
	for _, item := range []struct {
		url  string
		same bool
	}{
		{"https://web.example/other", true},
		{"https://WEB.example/other", true},
		{"https://web.example:8888/other", false},
		{"https://web.example.evil/other", false},
		{"https://web.example@evil.example/", false},
		{"http://web.example/", false},
		{"file:///C:/Windows/", false},
	} {
		if got := SameOrigin(origin, item.url); got != item.same {
			t.Errorf("SameOrigin(%q, %q) = %v", origin, item.url, got)
		}
	}
}

func TestAllowsSecureUpgradeOnlyOnSameDefaultPortHost(t *testing.T) {
	for _, item := range []struct {
		before, after string
		want          bool
	}{
		{"http://app.example", "https://app.example", true},
		{"http://app.example:80/", "https://APP.example:443/", true},
		{"http://app.example:80/", "https://app.example:8443/", false},
		{"http://app.example/", "https://www.app.example/", false},
		{"https://app.example/", "http://app.example/", false},
	} {
		if got := AllowsSecureUpgrade(item.before, item.after); got != item.want {
			t.Errorf("upgrade from %q to %q = %v", item.before, item.after, got)
		}
	}
}

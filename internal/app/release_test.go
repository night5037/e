package app

import (
	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
	"os"
	"path/filepath"
	"testing"
)

func TestReleaseGuard(t *testing.T) {
	dir := t.TempDir()
	if CheckRelease(dir) == nil {
		t.Fatal("missing volume passed")
	}
	if err := os.WriteFile(filepath.Join(dir, ".writer"), nil, 0600); err != nil {
		t.Fatal(err)
	}
	if err := CheckRelease(dir); err != nil {
		t.Fatal(err)
	}
	entries, _ := os.ReadDir(dir)
	if len(entries) != 1 {
		t.Fatal("preflight wrote data")
	}
	channel := filepath.Join(dir, channelName)
	session, err := preview.OpenSession(channel)
	if err != nil {
		t.Fatal(err)
	}
	a := application{path: filepath.Join(dir, settingsName), channel: session, settings: config.Default()}
	a.settings.Paused = true
	if err := a.releaseCheckpoint(); err != nil {
		t.Fatal(err)
	}
	a.settings.Paused = false
	if err := a.releaseCheckpoint(); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "backups", "before-v"+Version, settingsName)
	if c, err := config.Load(path); err != nil || !c.Paused {
		t.Fatal("checkpoint changed")
	}
	if err := os.Remove(path); err != nil {
		t.Fatal(err)
	}
	if a.releaseCheckpoint() == nil {
		t.Fatal("damaged checkpoint accepted")
	}
	const unsupported = `{"Version":9999}`
	if err := os.WriteFile(channel, []byte(unsupported), 0600); err != nil {
		t.Fatal(err)
	}
	if CheckRelease(dir) == nil {
		t.Fatal("future schema passed")
	}
	if b, err := os.ReadFile(channel); err != nil || string(b) != unsupported {
		t.Fatal("preflight modified data")
	}
}

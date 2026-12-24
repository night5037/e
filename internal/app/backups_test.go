package app

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
)

func TestSnapshotRecovery(t *testing.T) {
	dir := t.TempDir()
	s, err := preview.OpenSession(filepath.Join(dir, channelName))
	if err != nil {
		t.Fatal(err)
	}
	a := application{channel: s, path: filepath.Join(dir, settingsName), settings: config.Default()}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if reply, _ := s.Try(t.Context(), "you", "~remind 30s recover-me", true, true, now); !strings.Contains(reply, "#1") {
		t.Fatal(reply)
	}
	a.settings.Paused = true
	if err = a.backup(now); err != nil {
		t.Fatal(err)
	}
	a.settings.Paused = false
	s.Try(t.Context(), "you", "~unset 1", true, true, now)
	if err = a.backup(now.Add(time.Hour)); err != nil {
		t.Fatal(err)
	}
	root := filepath.Join(dir, "backups")
	saved := filepath.Join(root, "daily-2026-12-24")
	copyDir := t.TempDir()
	for _, n := range []string{channelName, settingsName} {
		b, err := os.ReadFile(filepath.Join(saved, n))
		if err != nil {
			t.Fatal(err)
		}
		if err = os.WriteFile(filepath.Join(copyDir, n), b, 0600); err != nil {
			t.Fatal(err)
		}
	}
	cfg, err := config.Load(filepath.Join(copyDir, settingsName))
	if err != nil || !cfg.Paused {
		t.Fatal("pause state lost")
	}
	recovered, err := preview.OpenSession(filepath.Join(copyDir, channelName))
	if err != nil {
		t.Fatal(err)
	}
	batch, err := recovered.Notices("you", "", now.Add(time.Minute))
	if err != nil || len(batch.Messages) != 1 || !strings.Contains(batch.Messages[0], "recover-me") {
		t.Fatal("reminder lost")
	}
	if err := os.Mkdir(filepath.Join(root, "daily-2000-01-01"), 0700); err != nil {
		t.Fatal(err)
	}
	for i := 1; i <= 45; i++ {
		if err = a.backup(now.AddDate(0, 0, i)); err != nil {
			t.Fatal(err)
		}
	}
	entries, err := os.ReadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	daily, weekly := 0, 0
	for _, e := range entries {
		if e.Name() == "daily-2000-01-01" {
			continue
		}
		if strings.HasPrefix(e.Name(), "daily-") {
			daily++
		}
		if strings.HasPrefix(e.Name(), "weekly-") {
			weekly++
		}
	}
	if daily != 7 || weekly != 4 || len(entries) != 12 {
		t.Fatalf("retained %d daily and %d weekly", daily, weekly)
	}
	if _, err = os.Stat(saved); !os.IsNotExist(err) {
		t.Fatal("old snapshot retained")
	}
}

func TestBadSnapshotPreservesPrevious(t *testing.T) {
	dir := t.TempDir()
	s, _ := preview.OpenSession("")
	a := application{channel: s, path: filepath.Join(dir, settingsName), settings: config.Default()}
	now := time.Date(2026, 12, 24, 12, 0, 0, 0, time.UTC)
	if err := a.backup(now); err != nil {
		t.Fatal(err)
	}
	a.settings.Port = 0
	if err := a.backup(now.AddDate(0, 0, 10)); err == nil {
		t.Fatal("invalid backup succeeded")
	}
	if err := checkPair(filepath.Join(dir, "backups", "daily-2026-12-24")); err != nil {
		t.Fatal(err)
	}
}

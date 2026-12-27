package app

import (
	"bytes"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/config"
	"github.com/night5037/e/internal/preview"
)

// Exercise all three recovery points with one unacknowledged reminder and
// another still scheduled. Every restore runs on a fresh, isolated volume.
func TestIsolatedBackupRestore(t *testing.T) {
	open := func(dir string) *preview.Session {
		t.Helper()
		s, err := preview.OpenSession(filepath.Join(dir, channelName))
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	read := func(dir, name string) []byte {
		t.Helper()
		raw, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			t.Fatal(err)
		}
		return raw
	}
	notices := func(s *preview.Session, user, ack string, now time.Time) preview.Batch {
		t.Helper()
		b, err := s.Notices(user, ack, now)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	root := t.TempDir()
	s := open(root)
	base := time.Date(2026, 12, 27, 18, 0, 0, 0, time.UTC)
	for _, line := range []string{"~remind 5s first", "~remind 5m second", "~language es"} {
		if reply, diag := s.Try(t.Context(), "you", line, true, true, base); reply == "" || diag != "" {
			t.Fatalf("%q: %q %q", line, reply, diag)
		}
	}
	now := base.Add(time.Minute)
	first := notices(s, "you", "", now)
	if first.ID == "" || len(first.Messages) != 1 || !strings.Contains(first.Messages[0], "first") {
		t.Fatal(first)
	}
	want := config.Config{Port: 37989, Help: true, Paused: true}
	a := application{settings: want, path: filepath.Join(root, settingsName), channel: s}
	if err := a.backup(now); err != nil {
		t.Fatal(err)
	}
	if err := a.releaseCheckpoint(); err != nil {
		t.Fatal(err)
	}
	// Change the source after backup to catch accidental use of current data.
	notices(s, "you", first.ID, now)
	s.Try(t.Context(), "you", "~language en", true, true, now)
	for _, snapshot := range []string{"daily-2026-12-27", "weekly-2026-12-21", "before-v" + Version} {
		t.Run(snapshot, func(t *testing.T) {
			src := filepath.Join(root, "backups", snapshot)
			dir := t.TempDir()
			write := func(name string, raw []byte) {
				t.Helper()
				if err := os.WriteFile(filepath.Join(dir, name), raw, 0600); err != nil {
					t.Fatal(err)
				}
			}
			write(".writer", nil)
			cfg, channel := read(src, settingsName), read(src, channelName)
			write(settingsName, cfg)
			if checkPair(dir) == nil {
				t.Fatal("missing channel accepted")
			}
			write(channelName, channel[:len(channel)/2])
			if checkPair(dir) == nil || CheckRelease(dir) == nil {
				t.Fatal("truncated channel accepted")
			}
			write(channelName, channel)
			if err := checkPair(dir); err != nil {
				t.Fatal(err)
			}
			if err := CheckRelease(dir); err != nil {
				t.Fatal(err)
			}
			if got, err := config.Load(filepath.Join(dir, settingsName)); err != nil || got != want {
				t.Fatalf("restored config %+v, %v", got, err)
			}
			restored := open(dir)
			if restored.Language("you") != "es" || restored.Language("guest") == "es" {
				t.Fatal("profile preferences not isolated")
			}
			if q := restored.Stats(now); q.Scheduled != 1 || q.Unconfirmed != 1 {
				t.Fatalf("restored queue %+v", q)
			}
			if b := notices(restored, "guest", first.ID, now); b.ID != "" {
				t.Fatal("receipt crossed users")
			}
			if b := notices(restored, "you", "wrong", now); b.ID != first.ID || !slices.Equal(b.Messages, first.Messages) {
				t.Fatal("receipt identity lost")
			}
			if b := notices(restored, "you", first.ID, now); b.ID != "" {
				t.Fatal("acknowledged batch replayed")
			}
			later := now.Add(5 * time.Minute)
			restarted := open(dir)
			second := notices(restarted, "you", "", later)
			if second.ID == "" || second.ID == first.ID || len(second.Messages) != 1 || !strings.Contains(second.Messages[0], "second") {
				t.Fatal(second)
			}
			notices(restarted, "you", second.ID, later)
			if b := notices(open(dir), "you", "", later); b.ID != "" {
				t.Fatal("delivered twice after restart")
			}
			if !bytes.Equal(read(src, settingsName), cfg) || !bytes.Equal(read(src, channelName), channel) {
				t.Fatal("restore modified backup")
			}
		})
	}
}

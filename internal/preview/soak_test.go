package preview

import (
	"fmt"
	"path/filepath"
	"testing"
	"time"
)

// Advance the logical clock one hour per round using a real temporary file.
func TestReminderWeek(t *testing.T) {
	path := filepath.Join(t.TempDir(), "channel.local.json")
	open := func() *Session {
		t.Helper()
		s, err := OpenSession(path)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	s := open()
	start := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	for i := 0; i < 7*24; i++ {
		now := start.Add(time.Duration(i) * time.Hour)
		user, peer := "you", "guest"
		if i%2 != 0 {
			user, peer = peer, user
		}
		reply, _ := s.Try(t.Context(), user, "~remind 5m test", true, true, now)
		if reply == "" {
			t.Fatalf("hour %d: timer rejected", i)
		}
		s = open()
		late := now.Add(7 * time.Minute)
		if q := s.Stats(late); q.Overdue != 1 || q.OldestDueSeconds != 120 {
			t.Fatalf("hour %d: %+v", i, q)
		}
		if b, err := s.Notices(peer, "", late); err != nil || b.ID != "" {
			t.Fatal("cross-user notice")
		}
		b, err := s.Notices(user, "", late)
		if err != nil || b.ID == "" || len(b.Messages) != 1 || b.Messages[0] != fmt.Sprintf("Reminder #%d • test", i+1) {
			t.Fatalf("hour %d: unexpected delivery", i)
		}
		s = open()
		if retry, err := s.Notices(user, "", late); err != nil || retry.ID != b.ID {
			t.Fatal("receipt changed")
		}
		if next, err := s.Notices(user, b.ID, late); err != nil || next.ID != "" {
			t.Fatal("ack failed")
		}
		s = open()
		if q := s.Stats(late); q != (QueueStats{}) {
			t.Fatalf("hour %d: residual queue %+v", i, q)
		}
	}
}

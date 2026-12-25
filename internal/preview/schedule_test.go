package preview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"
	_ "time/tzdata"
)

func TestCalendarAlerts(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 3, 12, 12, 0, 0, 0, zone)
	path := filepath.Join(t.TempDir(), "channel.json")
	s, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	check := func(line, want string) {
		t.Helper()
		got, diag := s.Try(t.Context(), "you", line, true, true, now)
		if !strings.Contains(got, want) || diag != "" {
			t.Fatalf("%s: %q %q", line, got, diag)
		}
	}
	check("~remindat 2027-03-14 02:30 missing", "valid future")
	check("~remindat 2027-03-01 02:30 past", "valid future")
	check("~remindat 2027-03-14 12:00 meeting", "16:00:00 UTC")
	check("~reschedule 1 30m", "moved")
	check("~nextreminder", "30m")
	check("~unset 1", "canceled")
	check("~repeatreminder 1d 8 invalid", "1 to 7")
	check("~repeatreminder 1h 3 invalid", "1d or 1w")
	check("~repeatreminder 1d 4 stretch", "4 notices")
	s, err = OpenSession(path)
	if err != nil || s.data.Version != 2 {
		t.Fatal("schema upgrade", err)
	}
	r := s.data.Timers.Pending[0]
	if r.Future[0].Sub(r.At) != 23*time.Hour {
		t.Fatal("wall clock drift")
	}
	now = now.AddDate(0, 0, 3)
	b, err := s.Notices("you", "", now)
	if err != nil || len(b.Messages) != 1 || len(s.data.Timers.Pending) != 1 {
		t.Fatal("missed repeat handling", b, err)
	}
	check("~snooze 2 10m", "#3")
	check("~snooze 2 10m", "No matching")
	check("~unset 2", "canceled")
	check("~pausealerts 1h", "paused")
	now = now.Add(20 * time.Minute)
	if got, err := s.Notices("you", b.ID, now); err != nil || got.ID != "" || s.Stats(now).Overdue != 0 {
		t.Fatal("pause", got, err)
	}
	s, err = OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	check("~unpausealerts", "resumed")
	if got, err := s.Notices("you", "", now); err != nil || len(got.Messages) != 1 || !strings.Contains(got.Messages[0], "#3") {
		t.Fatal(got, err)
	}
	check("~repeatreminder 1w 7 walk", "7 notices")
	if len(s.data.Timers.Pending[0].Future) != 6 {
		t.Fatal("weekly series")
	}
	at, ok := wall("2027-11-07", "01:30:00", zone)
	if !ok || at.UTC().Hour() != 5 {
		t.Fatal("ambiguous local time", at)
	}
}

func TestIncomingConsentAndChat(t *testing.T) {
	path := filepath.Join(t.TempDir(), "channel.json")
	now := time.Now()
	s, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	send := func(who, line, want string) {
		t.Helper()
		reply, diag := s.Try(t.Context(), who, line, true, true, now)
		if !strings.Contains(reply, want) || diag != "" {
			t.Fatal(line, reply, diag)
		}
	}
	notices := func(ack string) Batch {
		t.Helper()
		b, err := s.Notices("guest", ack, now)
		if err != nil {
			t.Fatal(err)
		}
		return b
	}
	send("you", "~nextchat @guest private", "Unavailable")
	send("guest", "~optin incoming", "enabled")
	send("you", "~nextchat @guest private", "queued")
	send("you", "~reminduser @guest 1m meetup", "#2")
	send("guest", "~remind 1m personal", "#3")
	s, err = OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	send("guest", "~ping", "Pong")
	send("you", "hello", "")
	if notices("").ID != "" {
		t.Fatal("wrong chat event")
	}
	send("guest", "hello", "")
	now = now.Add(time.Minute)
	b := notices("")
	if len(b.Messages) != 3 || !strings.Contains(b.Messages[0], "from @you") {
		t.Fatal(b)
	}
	send("guest", "~block @you reminders", "Blocked")
	if got := notices(""); got.ID != b.ID || len(got.Messages) != 1 || !strings.Contains(got.Messages[0], "personal") {
		t.Fatal(got)
	}
	send("guest", "~snooze 1 1m", "No matching")
	send("you", "~nextchat @guest blocked", "Unavailable")
	send("guest", "~unblock @you reminders", "Unblocked")
	send("you", "~nextchat @guest removed", "queued")
	send("guest", "~optout incoming", "disabled")
	send("guest", "hello", "")
	if notices(b.ID).ID != "" {
		t.Fatal("revoked notice")
	}
	send("you", "~reminduser @guest 1s blocked", "Unavailable")
}

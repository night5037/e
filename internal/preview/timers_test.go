package preview

import (
	"encoding/json"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestTimerPrivacyAndDelivery(t *testing.T) {
	var s timerState
	now := time.Unix(0, 0)
	for _, u := range []string{"alice", "bob"} {
		answer := s.command(u, "remind", []string{"1m2s", u + " secret"}, now)
		if strings.Contains(answer, "secret") || !strings.Contains(answer, "UTC") {
			t.Fatal(answer)
		}
	}
	if s.command("bob", "unset", []string{"1"}, now) != s.command("bob", "unset", []string{"45"}, now) {
		t.Fatal("cross-user disclosure")
	}
	if got := s.command("alice", "reminders", nil, now); strings.Contains(got, "secret") || strings.Contains(got, "#2") || !strings.Contains(got, "#1 ") {
		t.Fatal(got)
	}
	at := now.Add(62 * time.Second)
	if len(s.due("alice", at.Add(-1))) != 0 {
		t.Fatal("early")
	}
	if m := s.due("alice", at); len(m) != 1 || !strings.Contains(m[0], "alice secret") {
		t.Fatal(m)
	}
	if len(s.due("alice", at)) != 0 || len(s.due("bob", at)) != 1 {
		t.Fatal("duplicate or missing reminder")
	}
}
func TestTimerOrderingAndPages(t *testing.T) {
	var s timerState
	now := time.Unix(0, 0)
	for n := 6; n >= 1; n-- {
		s.command("u", "remind", []string{strconv.Itoa(n) + "s", "hidden"}, now)
	}
	if got := s.command("u", "reminders", []string{"2"}, now); !strings.Contains(got, "2/2") || !strings.Contains(got, "#1 ") || strings.Contains(got, "#2 ") {
		t.Fatal(got)
	}
	s.command("u", "reminders", []string{"9223372036854775807"}, now)
	s.command("u", "unset", []string{"6"}, now)
	if got := s.due("u", now.Add(10*time.Second)); len(got) != 5 || !strings.Contains(got[0], "#5 ") {
		t.Fatal(got)
	}
	s.command("u", "remind", []string{"1s", "remove"}, now)
	s.clear("u")
	if got := s.command("v", "remind", []string{"1s", "keep"}, now); !strings.Contains(got, "#8 ") {
		t.Fatal(got)
	}
	s.clear("u")
	if len(s.due("u", now.Add(time.Second))) != 0 || len(s.due("v", now.Add(time.Second))) != 1 {
		t.Fatal("clear failed")
	}
}
func TestReminderDelayAndBounds(t *testing.T) {
	if d, ok := reminderDelay("1w1d2h3m4s"); !ok || d != 194*time.Hour+3*time.Minute+4*time.Second {
		t.Fatal(d)
	}
	for _, raw := range []string{"", "2", "1z", "1s0m", "-1s", "0s", "99999999999999999999w", "9223372036s1s"} {
		if _, ok := reminderDelay(raw); ok {
			t.Fatal(raw)
		}
	}
	var s timerState
	for range remindersPerUser + 1 {
		s.command("u", "remind", []string{"1s", "note"}, time.Time{})
	}
	if len(s.Pending) != remindersPerUser {
		t.Fatal("user cap")
	}
	for n := range remindersPerSession {
		s.command(strconv.Itoa(n), "remind", []string{"1s", "note"}, time.Time{})
	}
	if len(s.Pending) != remindersPerSession {
		t.Fatal("session cap")
	}
}
func TestTimerStateRoundTrip(t *testing.T) {
	var before, after timerState
	now := time.Unix(0, 0)
	before.command("u", "remind", []string{"2h", "stretch"}, now)
	b, err := json.Marshal(before)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(b, &after); err != nil {
		t.Fatal(err)
	}
	if got := after.due("u", now.Add(2*time.Hour)); len(got) != 1 || !strings.Contains(got[0], "stretch") {
		t.Fatal(got)
	}
	if got := after.command("u", "remind", []string{"1h", "again"}, now); !strings.Contains(got, "#2 ") {
		t.Fatal(got)
	}
}

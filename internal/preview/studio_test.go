package preview

import (
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestStudioPrecedenceAndIsolation(t *testing.T) {
	path := filepath.Join(t.TempDir(), "test.json")
	s, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2027, 1, 3, 8, 0, 0, 0, time.UTC)
	check := func(user, line, want string) {
		t.Helper()
		r, d := s.Try(t.Context(), user, line, true, true, now)
		if !strings.Contains(r+d, want) || want == "" && r+d != "" {
			t.Fatal(line, r, d, want)
		}
	}
	for _, invalid := range [][2]string{{"help", "x"}, {"rem", "x"}, {"song", "x"}, {"safe", "{token}"}, {"safe", "~ping"}, {"safe", "@guest"}, {"safe", "<script>"}} {
		if s.Configure("save", invalid[0], invalid[1], "Both") == nil {
			t.Fatal("invalid template", invalid)
		}
	}
	configure := func(action, key, value, mode string) {
		t.Helper()
		if err := s.Configure(action, key, value, mode); err != nil {
			t.Fatal(err)
		}
	}
	configure("save", "hello", "Hi {user} in {channel} · {mode}", "Offline")
	check("you", "~hello", "Hi you in yourragegaming · Offline")
	check("you", "~alias hello ping", "saved")
	check("you", "~hello", "Pong")
	check("guest", "~hello", "Hi guest")
	check("you", "~ping | ~remind 1m hidden", "read-only")
	check("you", "~reminders", "No pending")
	check("you", "~ping | ~channelid", "36926489")
	configure("disable", "General", "", "Live")
	configure("mode", "", "", "Live")
	check("you", "~hello", "Unavailable")
	check("you", "~ping | ~channelid", "unavailable")
	check("guest", "~hello", "unavailable")
	check("you", "~cookie @guest", "Unavailable")
	configure("mode", "", "", "Offline")
	check("you", "~tz America/New_York", "Saved")
	check("you", "~clockformat 12h", "Saved")
	check("you", "~remindat 2027-01-03 18:00 private", "23:00:00 UTC")
	check("guest", "~remind 1h guest-secret", "#2")
	check("guest", "~block @you afk", "Blocked")
	check("you", "~optin profile", "enabled")
	check("you", "~bio first bio", "updated")
	s, err = OpenSession(path)
	if err != nil || s.data.Version != ChannelVersion {
		t.Fatal(err)
	}
	check("you", "~reminders", "06:00:00 PM")
	check("you", "~hello", "Pong")
	check("you", "~profile", "first bio")
	data, err := s.Export("you")
	raw, _ := json.Marshal(data)
	if err != nil || strings.Contains(string(raw), "guest-secret") || !strings.Contains(string(raw), "private") {
		t.Fatal("export scope")
	}
	if s.Forget("you", "DELETE guest") == nil {
		t.Fatal("confirmation ignored")
	}
	check("you", "~reminders", "#1")
	if err = s.Forget("you", "DELETE you"); err != nil {
		t.Fatal(err)
	}
	s, err = OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	check("you", "~hello", "Hi you")
	check("you", "~profile", "~optin")
	check("you", "~reminders", "No pending")
	check("guest", "~reminders", "#2")
	if s.data.Prefs.allowed("guest", "you", "afk") {
		t.Fatal("deleted another profile's block")
	}
}

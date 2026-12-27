package preview

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestActivityConsent(t *testing.T) {
	p := filepath.Join(t.TempDir(), "channel.json")
	s, e := OpenSession(p)
	if e != nil {
		t.Fatal(e)
	}
	now := time.Now().UTC()
	try := func(u, l, w string) {
		t.Helper()
		r, d := s.Try(t.Context(), u, l, true, true, now)
		if !strings.Contains(r+d, w) {
			t.Fatal(l, r, d, w)
		}
	}
	try("you", "before", "")
	try("you", "?optin stats", "enabled")
	try("you", "secret text", "")
	s.data.Controls.Online = true
	try("you", "second", "")
	try("you", "?offlinerscore", "50.0%")
	s, e = OpenSession(p)
	if e != nil {
		t.Fatal(e)
	}
	try("guest", "?linecount @you", "optin")
	try("guest", "?optin stats", "enabled")
	try("guest", "?linecount @you", "No shared")
	try("guest", "?optin leaderboard", "Joined")
	try("guest", "?linecount @you", "No shared")
	try("you", "?optin leaderboard", "Joined")
	try("guest", "?linecount @you", "2 messages")
	try("you", "?optout leaderboard", "Removed")
	try("guest", "?linecount @you", "No shared")
	try("you", "?linecount", "2 messages")
	try("you", "?optin leaderboard", "Joined")
	try("you", "?block @guest stats", "Blocked")
	try("guest", "?linecount @you", "No shared")
	try("you", "?optout stats", "deleted")
	if s.data.Activity.Days["you"] != nil {
		t.Fatal("retained counts")
	}
	b, e := os.ReadFile(p)
	if e != nil || strings.Contains(string(b), "secret text") {
		t.Fatal("storage")
	}
}

func TestActivityCoverage(t *testing.T) {
	a := activityState{Days: map[string]map[string]dayTotals{"you": {
		"2026-01-01": {Lines: 20},
		"2026-01-06": {Lines: 4, Offline: 1},
		"2026-01-08": {Commands: map[string]int{"ping": 3}},
	}}}
	r := a.lookup("you", "activity", []string{"7d"}, time.Date(2026, 1, 9, 6, 0, 0, 0, time.UTC))
	for _, v := range []string{"recorded 2026-01-06 to 2026-01-08", "4 messages", "1 offline", "3 live", "3 commands"} {
		if !strings.Contains(r, v) {
			t.Fatal(r)
		}
	}
}

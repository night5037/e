package preview

import (
	"strings"
	"testing"
	"time"
)

func TestAwayMentionAndReturn(t *testing.T) {
	var a awayState
	now := time.Unix(12345, 0)
	allow := func(target string) bool { return target == "alex" }
	a.Set("alex", "afk", "studying", now)
	for _, text := range []string{"alex", "mail@alex", "@alex123", "@alex_", "~ping @alex", "@"} {
		if a.chat("sam", text, now, allow) != "" {
			t.Errorf("matched %q", text)
		}
	}
	if a.chat("sam", "@alex", now, nil) != "" || a.chat("sam", "@alex", now, func(string) bool { return false }) != "" {
		t.Fatal("ignored privacy rule")
	}
	if a.chat("alex", "~ping", now, allow) != "" {
		t.Fatal("command cleared status")
	}
	if got := a.chat("sam", "hey @Alex!", now, allow); !strings.Contains(got, "studying") {
		t.Fatal("no direct notification")
	}
	if a.chat("sam", "@alex", now, allow) != "" {
		t.Fatal("duplicate notification")
	}
	if got := a.chat("alex", "hi", now, allow); !strings.Contains(got, "Welcome back") {
		t.Fatal("no return")
	}
	if a.chat("alex", "hi", now, allow) != "" || a.chat("jo", "@alex", now, allow) != "" {
		t.Fatal("return repeated or stale status")
	}
	if got := a.Set("alex", "rafk", "", now.Add(time.Minute)); !strings.Contains(got, "restored") {
		t.Fatal("restore at boundary failed")
	}
	if a.chat("sam", "@alex", now.Add(time.Minute), allow) != "" {
		t.Fatal("replayed notification after restore")
	}
	if got := a.chat("jo", "@alex", now.Add(time.Minute), allow); !strings.Contains(got, "studying") {
		t.Fatal("lost note")
	}
}

func TestAwayExpiryAndClear(t *testing.T) {
	var a awayState
	now := time.Unix(12345, 0)
	allow := func(string) bool { return true }
	a.clear("alex")
	a.Set("alex", "gn", "", now)
	if got := a.chat("sam", "@alex", now, allow); !strings.Contains(got, "Goodnight") {
		t.Fatal("wrong status")
	}
	a.chat("alex", "hi", now, allow)
	a.Set("alex", "rafk", "", now.Add(time.Minute+time.Nanosecond))
	if len(a.entries) != 0 {
		t.Fatal("expired status retained")
	}
	a.Set("alex", "afk", "", now)
	a.chat("alex", "hi", now, allow)
	a.clear("alex")
	a.Set("alex", "rafk", "", now)
	if a.chat("sam", "@alex", now, allow) != "" {
		t.Fatal("restored after clear")
	}
}

func TestUnsafeAwayNote(t *testing.T) {
	now := time.Unix(12345, 0)
	for _, note := range []string{"@name", "hi\rbye", "hi\nbye", "<tag>", "https://example.org", "www.example.org", "\u202e", "\x00", "\xff", strings.Repeat("🍎", 401)} {
		var a awayState
		a.Set("alex", "afk", "old", now)
		a.Set("alex", "gn", note, now)
		reply := a.chat("sam", "@alex", now, func(string) bool { return true })
		if !strings.Contains(reply, "old") {
			t.Fatal("invalid note replaced valid status")
		}
	}
}

func TestAwayBreakDeadline(t *testing.T) {
	var a awayState
	now := time.Unix(12345, 0)
	a.BRB("you", "dinner", now)
	for _, test := range []struct {
		target           string
		allowed, visible bool
	}{
		{"@YOU", false, false}, {"@you", true, true}, {"guest", true, false},
	} {
		got := a.Status("guest", test.target, now, test.allowed)
		if strings.Contains(got, "dinner") != test.visible {
			t.Fatal(got)
		}
	}
	if got := a.Status("you", "", now.Add(14*time.Minute), true); !strings.Contains(got, "BRB") {
		t.Fatal(got)
	}
	deadline := now.Add(15 * time.Minute)
	a.chat("you", "oops", deadline.Add(-30*time.Second), nil)
	if got := a.Set("you", "rafk", "", deadline.Add(-10*time.Second)); !strings.Contains(got, "restored") {
		t.Fatal(got)
	}
	a.chat("you", "oops", deadline.Add(-time.Second), nil)
	if got := a.Set("you", "rafk", "", deadline); strings.Contains(got, "restored") {
		t.Fatal("expired break restored")
	}
	if a.entries["you"] != nil {
		t.Fatal("expired status retained")
	}
	a.Set("you", "gn", "", deadline)
	a.chat("you", "oops", deadline, nil)
	a.Back("you", deadline)
	a.Set("you", "rafk", "", deadline)
	if a.entries["you"] != nil {
		t.Fatal("explicit return could be undone")
	}
}

func TestAwayLocalClock(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ now, clock, want string }{
		{"2026-12-31T23:59:12-05:00", "00:01", "2027-01-01T00:01:00-05:00"},
		{"2026-01-01T14:30:00-05:00", "14:30", "2026-01-02T14:30:00-05:00"},
		{"2026-03-08T01:55:00-05:00", "03:20", "2026-03-08T03:20:00-04:00"},
		{"2026-03-08T01:59:00-05:00", "02:10", ""},
		{"2026-03-07T23:59:00-05:00", "02:10", ""},
		{"2026-11-01T01:45:00-04:00", "01:30", "2026-11-01T01:30:00-05:00"},
		{"2026-01-01T10:00:00-05:00", "24:00", ""},
		{"2026-01-01T10:00:00-05:00", "9:00", ""},
	} {
		now, err := time.Parse(time.RFC3339, tc.now)
		if err != nil {
			t.Fatal(err)
		}
		end, ok := nextClock(now.In(zone), tc.clock)
		if ok != (tc.want != "") || ok && end.Format(time.RFC3339) != tc.want {
			t.Fatalf("%s %s got %s, %t", tc.now, tc.clock, end, ok)
		}
	}
	var a awayState
	now := time.Date(2026, 12, 25, 8, 0, 0, 0, zone)
	a.Until("you", "08:01", "dinner", now)
	a.BRB("you", "@unsafe", now)
	a.Until("you", "11:15", "@unsafe", now)
	a.Until("you", "09:77", "bogus", now)
	if got := a.Status("you", "", now, true); !strings.Contains(got, "08:01 EST") || !strings.Contains(got, "dinner") {
		t.Fatal(got)
	}
	if got := a.chat("guest", "@you", now.Add(time.Minute), func(string) bool { return true }); got != "" {
		t.Fatal("late notice", got)
	}
}

func TestAwayQuiet(t *testing.T) {
	var a awayState
	now := time.Unix(12345, 0)
	allow := func(string) bool { return true }
	a.Set("you", "afk", "private", now)
	a.Quiet("you", "1m30s", now)
	a.Quiet("you", "not-a-duration", now)
	if a.chat("guest", "@you", now, allow) != "" || strings.Contains(a.Status("guest", "you", now, true), "private") {
		t.Fatal("quiet disclosed status")
	}
	if !strings.Contains(a.Status("you", "", now, true), "private") {
		t.Fatal("self status hidden")
	}
	a.Quiet("guest", "1h", now)
	at := now.Add(90 * time.Second)
	if a.chat("guest", "@you", at, allow) != "" {
		t.Fatal("quiet sender received automated notice")
	}
	a.Resume("guest", at)
	if got := a.chat("guest", "@you", at, allow); !strings.Contains(got, "private") {
		t.Fatal("quiet consumed the mention", got)
	}
	a.Quiet("you", "1m", at)
	if got := a.chat("you", "hello", at, allow); got != "" {
		t.Fatal(got)
	}
	if got := a.Status("you", "", at, true); strings.Contains(got, "private") {
		t.Fatal("quiet prevented return")
	}
}

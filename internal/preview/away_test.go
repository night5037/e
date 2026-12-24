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
	a.set("alex", "afk", "studying", now)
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
	if got := a.set("alex", "rafk", "", now.Add(time.Minute)); !strings.Contains(got, "restored") {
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
	a.set("alex", "gn", "", now)
	if got := a.chat("sam", "@alex", now, allow); !strings.Contains(got, "Goodnight") {
		t.Fatal("wrong status")
	}
	a.chat("alex", "hi", now, allow)
	a.set("alex", "rafk", "", now.Add(time.Minute+time.Nanosecond))
	if len(a.entries) != 0 {
		t.Fatal("expired status retained")
	}
	a.set("alex", "afk", "", now)
	a.chat("alex", "hi", now, allow)
	a.clear("alex")
	a.set("alex", "rafk", "", now)
	if a.chat("sam", "@alex", now, allow) != "" {
		t.Fatal("restored after clear")
	}
}

func TestUnsafeAwayNote(t *testing.T) {
	now := time.Unix(12345, 0)
	for _, note := range []string{"@name", "hi\rbye", "hi\nbye", "<tag>", "https://example.org", "www.example.org", "\u202e", "\x00", "\xff", strings.Repeat("🍎", 401)} {
		var a awayState
		a.set("alex", "afk", "old", now)
		a.set("alex", "gn", note, now)
		reply := a.chat("sam", "@alex", now, func(string) bool { return true })
		if !strings.Contains(reply, "old") {
			t.Fatal("invalid note replaced valid status")
		}
	}
}

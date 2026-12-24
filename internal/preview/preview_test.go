package preview

import (
	"strings"
	"testing"
)

func TestCatalog(t *testing.T) {
	if Channel != "yourragegaming" || BroadcasterID != "36926489" || Prefix != "~" {
		t.Fatal("wrong channel or prefix")
	}
	if len(catalog) != 12 {
		t.Fatal("starter scope changed")
	}
	seen := map[string]bool{}
	for _, c := range catalog {
		if c.name == "" || c.description == "" {
			t.Fatal("incomplete entry")
		}
		for _, key := range []string{c.name, c.alias} {
			if key == "" {
				continue
			}
			if seen[key] || key != strings.ToLower(key) {
				t.Fatalf("invalid or duplicate trigger %s", key)
			}
			seen[key] = true
			if got := Reply("~help " + key); !strings.HasPrefix(got, "~"+c.name) || got != Reply("~commands ~"+c.name) {
				t.Errorf("lookup failed for %s", key)
			}
		}
	}
}

func TestIsolation(t *testing.T) {
	for _, in := range []string{"", "ordinary chat", " ~ping", "!ping", "#ping", "~", "~~help", "~unknown", "~remind 1m secret", "~ping password", "~help missing", "~help afk private", "~help\n~ping", "~help " + strings.Repeat("x", 2050)} {
		if Reply(in) != "" {
			t.Error("unexpected reply")
		}
	}
	if !strings.Contains(Reply("~PiNg"), "Local preview") || Reply("~commands") != Reply("~help") || !strings.Contains(Reply("~help"), "~optin") {
		t.Fatal("preview unavailable")
	}
}

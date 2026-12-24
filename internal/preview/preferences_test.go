package preview

import (
	"encoding/json"
	"testing"
)

func TestPreferenceScopes(t *testing.T) {
	var p preferences
	check := func(target, actor, feature string, want bool) {
		t.Helper()
		if p.allowed(target, actor, feature) != want {
			t.Fatalf("target %s actor %s feature %s want %t", target, actor, feature, want)
		}
	}
	check("a", "b", "all", true)
	p.command("a", "block", []string{"@B", "all"})
	check("a", "b", "afk", false)
	check("a", "a", "afk", true)
	check("b", "a", "afk", true)
	check("a", "c", "reminders", true)
	p.command("a", "unblock", []string{"@b", "gn"})
	check("a", "b", "rafk", true)
	check("a", "b", "remind", false)
	p.command("a", "optout", []string{"ALL"})
	check("a", "a", "afk", false)
	check("a", "b", "gn", false)
	p.command("a", "optin", []string{"reminders"})
	check("a", "a", "remind", true)
	check("a", "b", "remind", false)
	p.command("a", "unblock", []string{"@b", "all"})
	check("a", "b", "remind", true)
	check("a", "b", "afk", false)
	p.command("a", "optin", []string{"afk"})
	check("a", "b", "all", true)
	if len(p.Denied) != 0 {
		t.Fatal("stale preferences")
	}
}

func TestPreferenceInvalidInputs(t *testing.T) {
	var p preferences
	for _, args := range [][]string{nil, {"@bob"}, {"bob", "all"}, {"@bob", "unknown"}, {"@a", "all"}, {"@", "all"}} {
		p.command("a", "block", args)
	}
	p.command("a", "optout", nil)
	p.command("a", "optout", []string{"other"})
	if len(p.Denied) != 0 || p.allowed("a", "b", "unknown") {
		t.Fatal("invalid input accepted")
	}
}

func TestPreferenceJSON(t *testing.T) {
	var p, q preferences
	p.command("you", "block", []string{"@guest", "afk"})
	p.command("guest", "optout", []string{"reminders"})
	raw, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	if err = json.Unmarshal(raw, &q); err != nil {
		t.Fatal(err)
	}
	if q.allowed("you", "guest", "gn") || q.allowed("guest", "guest", "remind") || !q.allowed("you", "you", "gn") {
		t.Fatal("preferences changed after JSON round trip")
	}
}

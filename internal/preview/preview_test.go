package preview

import (
	"strings"
	"testing"

	"github.com/night5037/e/internal/command"
)

func TestCatalog(t *testing.T) {
	if Channel != "yourragegaming" || BroadcasterID != "36926489" || Prefix != "~" {
		t.Fatal("wrong channel or prefix")
	}
	if len(Catalog()) != 188 || len(Directory()) != 256 {
		t.Fatal("wrong directory size")
	}
	for _, label := range Catalog() {
		name, _, _ := strings.Cut(label, " ")
		c, ok := command.Lookup(strings.TrimPrefix(name, Prefix))
		if !ok {
			t.Fatal("missing entry")
		}
		if c.Access == "Owner" {
			if Reply("~help "+c.Name) != "" {
				t.Fatal("owner command exposed")
			}
			continue
		}
		if c.Name != "commands" && c.Name != "ping" {
			label += " (Dashboard only)"
		}
		for _, key := range append([]string{c.Name}, c.Aliases...) {
			if got := Reply("~help " + key); got != label || got != Reply("~commands "+name) {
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

func TestLocalDiagnostics(t *testing.T) {
	for _, tc := range []struct{ line, diagnostic string }{
		{"~remindme 20m private-note", "~remind is available in the dashboard."},
		{"~cancel private-note", "Usage: ~unset <id>"},
		{"~rem 20m private-note", ""},
	} {
		answer, hint := Try(t.Context(), tc.line, true, true)
		if answer != "" || hint != tc.diagnostic {
			t.Errorf("unexpected diagnostic %q", hint)
		}
	}
	if got := Reply("~help 7tv"); !strings.HasPrefix(got, "~seventv") || strings.HasSuffix(got, "(Planned)") {
		t.Errorf("bad numeric alias %q", got)
	}
	if Reply("~help poll") != "" {
		t.Error("listed an owner-only command")
	}
}

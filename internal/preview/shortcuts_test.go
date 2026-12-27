package preview

import (
	"encoding/json"
	"fmt"
	"os"
	"slices"
	"strings"
	"testing"
)

func TestShortcutIsolationAndPrecedence(t *testing.T) {
	var s shortcutState
	s.command("you", "alias", []string{"Pending", "myreminders"})
	s.command("guest", "alias", []string{"pending", "-help", "cancel"})
	raw, err := json.Marshal(s)
	if err != nil {
		t.Fatal(err)
	}
	var saved shortcutState
	if err := json.Unmarshal(raw, &saved); err != nil {
		t.Fatal(err)
	}
	if got, ok := saved.expand("you", "-PeNDing 2"); !ok || got != "-reminders 2" {
		t.Fatal(got)
	}
	if got, ok := saved.expand("guest", "-pending"); !ok || got != "-commands cancel" {
		t.Fatal(got)
	}
	if got := saved.command("guest", "aliases", nil); !strings.Contains(got, "-pending") || strings.Contains(got, "cancel") {
		t.Fatal(got)
	}
	copy := saved.export("you").(map[string]string)
	copy["pending"] = "-optin incoming"
	if v := saved["you"]["pending"]; v != "-reminders" {
		t.Fatal(v)
	}
	saved.command("guest", "unalias", []string{"PENDING"})
	if _, ok := saved.expand("guest", "-pending"); ok {
		t.Fatal("removed shortcut still active")
	}
	if _, ok := saved.expand("you", "-pending"); !ok {
		t.Fatal("removed another profile's shortcut")
	}
	saved.forget("you")
	if len(saved) != 0 {
		t.Fatal("forgotten profile still present")
	}
}

func TestShortcutLimits(t *testing.T) {
	var s shortcutState
	for i := 1; i <= shortcutLimit+1; i++ {
		s.command("you", "alias", []string{fmt.Sprintf("hot%02d", i), "ping"})
	}
	if len(s["you"]) != shortcutLimit {
		t.Fatal("limit")
	}
	if got := s.command("you", "aliases", []string{"2"}); !strings.HasSuffix(got, "-hot06 -hot07 -hot08 -hot09 -hot10") {
		t.Fatal(got)
	}
	if got := s.command("you", "aliases", []string{"9223372036854775807"}); strings.Contains(got, "-hot") {
		t.Fatal(got)
	}
	s.command("you", "alias", []string{"hot01", "status", "@guest"})
	if got, ok := s.expand("you", "-hot01"); !ok || got != "-status @guest" {
		t.Fatal(got)
	}
}

func TestShortcutSafety(t *testing.T) {
	var s shortcutState
	for _, args := range [][]string{
		{"ping", "status"}, {"HELP", "ping"}, {"7tv", "ping"}, {"Rem", "ping"}, {"a-b", "ping"},
		{"test", "afk"}, {"test", "optout", "all"}, {"test", "ping", "| -status"}, {"test", "poll"}, {"test", "status", "@bad-name"},
		{"test", "test"}, {"test", "alias", "test ping"}, {"test", "ping", "\n-ping"},
	} {
		s.command("you", "alias", args)
		if len(s) != 0 {
			t.Fatalf("allowed %v", args)
		}
	}
	// Treat restored targets as untrusted, including newly reserved names.
	s = shortcutState{"you": {"ping": "-status", "help": "-ping", "rem": "-ping", "7tv": "-ping", "write": "-back", "nested": "-write", "p": "-ping"}}
	for _, line := range []string{"-ping", "-help", "-rem", "-7tv", "-write", "-nested", "-p | -ping", "-p\n", "-p bad", " -p", "!p", "-p" + strings.Repeat(" ", 2050)} {
		if got, ok := s.expand("you", line); ok || got != line {
			t.Fatalf("expanded %q", line)
		}
	}
}

func TestReadOnlyChain(t *testing.T) {
	if parts, ok := splitChain("-ping | -HeLp cancel|-myreminders 1"); !ok || !slices.Equal(parts, []string{"-ping", "-HeLp cancel", "-myreminders 1"}) {
		t.Fatal(parts)
	}
	for _, line := range []string{"-ping", "ordinary | -ping", "!ping | -help"} {
		if _, ok := splitChain(line); ok {
			t.Fatalf("unexpected chain %q", line)
		}
	}
	for _, line := range []string{"-ping|", "-ping||-status", "-ping|-ping|-ping|-ping", "-ping|-afk", "-ping|-remind 1m hello", "-nextchat @you hi|-ping", "-ping|-forgetme", "-ping|-alias x ping", "-ping|-unknown", "-ping|-book Example", "-ping | ping", "-ping\n | -status", "-ping|-ping bad", "-ping | -help $(id)", "-ping|-ping" + strings.Repeat(" ", 2048)} {
		if got, ok := splitChain(line); !ok || len(got) > 0 {
			t.Fatalf("accepted unsafe chain %q", line)
		}
	}
}

func TestLegacyShortcutRestart(t *testing.T) {
	path := t.TempDir() + "/channel.json"
	if err := os.WriteFile(path, []byte(`{"Version":1,"Shortcuts":{"you":{"probe":"~ping"}}}`), 0600); err != nil {
		t.Fatal(err)
	}
	s, err := OpenSession(path)
	if err != nil {
		t.Fatal(err)
	}
	if got, ok := s.data.Shortcuts.expand("you", "-probe"); !ok || got != "-ping" {
		t.Fatal(got)
	}
	if _, ok := s.data.Shortcuts.expand("you", "~probe"); ok {
		t.Fatal("old prefix accepted")
	}
}

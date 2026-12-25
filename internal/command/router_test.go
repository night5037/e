package command

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/night5037/e/internal/commands"
)

func TestSpecificationExamples(t *testing.T) {
	data, err := os.ReadFile("testdata/examples.txt")
	if err != nil {
		t.Fatal(err)
	}
	examples := strings.Split(strings.TrimSpace(string(data)), "\n")
	if len(examples) != 256 || len(index.entries) != len(examples) || len(index.triggers) != 308 {
		t.Fatal("catalog coverage changed")
	}
	for i, s := range index.entries {
		line := examples[i]
		if strings.Fields(line)[0] != Prefix+s.Name {
			t.Fatalf("example %d mismatch", i)
		}
		original, err := Parse(Input{Text: line})
		if err != nil || original.Command.Name != s.Name {
			t.Errorf("failed %s: %v", s.Syntax(), err)
			continue
		}
		for _, key := range append([]string{s.Name}, s.Aliases...) {
			alias := Prefix + strings.ToUpper(key) + strings.TrimPrefix(line, Prefix+s.Name)
			got, err := Parse(Input{Text: alias})
			if err != nil || !reflect.DeepEqual(original, got) {
				t.Errorf("trigger %s did not resolve to %s", key, s.Name)
			}
		}
	}
	if _, ok := Lookup("rem"); ok {
		t.Error("reserved alias assigned")
	}
}

func TestDispatch(t *testing.T) {
	calls := 0
	h := func(ctx context.Context, r Request) (string, error) {
		calls++
		if r.Command.Name != "remind" || r.ID != "chat" || r.DeliveryID != "event" || r.UserID != "42" || !reflect.DeepEqual(r.Args, []string{"1h30m", "Bring  YRG Merch"}) {
			t.Fatal("lost identity or arguments")
		}
		return "handled", nil
	}
	handlers := map[string]Handler{"remind": h}
	router, err := New(handlers)
	if err != nil {
		t.Fatal(err)
	}
	delete(handlers, "remind")
	in := Input{ID: "chat", DeliveryID: "event", UserID: "42", Text: "~ReMiNdME 1h30m Bring  YRG Merch"}
	if _, reply, err := router.Dispatch(t.Context(), in); reply != "handled" || err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if _, _, err := router.Dispatch(ctx, in); !errors.Is(err, context.Canceled) {
		t.Fatal("ignored cancellation")
	}
	for _, line := range []string{"~remind", "~remind 5m", "~remindme 0m private", "~remindme 1m a\n~ping", "~remind\x00 1m a", "~remind 1m " + strings.Repeat("a", 2050), "~rem 1m a", " ~remind 1m a", "\"~remind 1m a\"", "~remind 1m \xff", "~remind 1m a\u2028~ping", "!remind 1m a"} {
		if _, answer, err := router.Dispatch(t.Context(), Input{Text: line}); err == nil || answer != "" {
			t.Error("unsafe dispatch")
		}
	}
	if calls != 1 {
		t.Fatal("duplicate or invalid handler invocation")
	}
	if _, _, err := router.Dispatch(t.Context(), Input{Text: "~poll question A B"}); err != ErrPlanned {
		t.Fatal("catalog enabled owner command")
	}
	for _, k := range []string{"remindme", "rem", "unknown", "REMIND"} {
		if _, err := New(map[string]Handler{k: h}); err == nil {
			t.Fatalf("bound %q", k)
		}
	}
}

func TestRegistryIntegrity(t *testing.T) {
	for _, bad := range []string{"null", "{", strings.Replace(string(planned), `"aliases": []`, `"aliases": ["help"]`, 1), strings.Replace(string(planned), `"aliases": []`, `"aliases": ["rem"]`, 1)} {
		if _, err := buildRegistry([]byte(bad), commands.Active()); err == nil {
			t.Fatal("invalid registry accepted")
		}
	}
	if _, err := buildRegistry([]byte("[]"), nil); err == nil {
		t.Fatal("empty registry accepted")
	}
	c, _ := Lookup("help")
	c.Aliases[0] = "test"
	check, _ := Lookup("commands")
	if check.Aliases[0] != "help" {
		t.Fatal("registry was mutated")
	}
}

func TestGeneratedDirectory(t *testing.T) {
	raw, err := os.ReadFile("catalog.json")
	if err != nil {
		t.Fatal(err)
	}
	var got []Spec
	if json.Unmarshal(raw, &got) != nil || !reflect.DeepEqual(got, Specs()) {
		t.Fatal("stale directory, run go generate ./internal/command")
	}
}

func TestTextDirectory(t *testing.T) {
	data, err := os.ReadFile("../../COMMANDS.txt")
	if err != nil {
		t.Fatal(err)
	}
	lines := strings.Split(strings.ReplaceAll(string(data), "\r\n", "\n"), "\n")
	i := 0
	for j, line := range lines {
		if len(line) < 6 || line[3:6] != "  ~" {
			continue
		}
		if i >= len(index.entries) {
			t.Fatal("extra entry", line)
		}
		s := index.entries[i]
		if line != fmt.Sprintf("%03d  %s    [%s]", s.Number, s.Syntax(), s.Stage) {
			t.Errorf("stale text entry %q", line)
		}
		aliases := ""
		if j+1 < len(lines) && strings.HasPrefix(lines[j+1], "     Alias") {
			aliases = strings.Join(strings.Fields(lines[j+1])[1:], " ")
		}
		if aliases != "" || len(s.Aliases) > 0 {
			if aliases != "~"+strings.Join(s.Aliases, ", ~") {
				t.Errorf("aliases for %s differ: %q", s.Name, aliases)
			}
		}
		i++
	}
	if i != len(index.entries) {
		t.Fatal("missing entries", i)
	}
}

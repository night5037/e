package command

import (
	"context"
	"errors"
	"os"
	"reflect"
	"strings"
	"testing"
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
	in := Input{"chat", "event", "42", "~ReMiNdME 1h30m Bring  YRG Merch"}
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
	for _, bad := range []string{"[]", "null", "{", strings.Replace(string(catalog), `"help"`, `"ping"`, 1), strings.Replace(string(catalog), `"help"`, `"rem"`, 1)} {
		if _, err := buildRegistry([]byte(bad)); err == nil {
			t.Fatal("invalid registry accepted")
		}
	}
	c, _ := Lookup("help")
	c.Aliases[0] = "test"
	check, _ := Lookup("commands")
	if check.Aliases[0] != "help" {
		t.Fatal("registry was mutated")
	}
}

func TestConsume(t *testing.T) {
	r, err := New(map[string]Handler{"ping": func(context.Context, Request) (string, error) { return "pong", nil }})
	if err != nil {
		t.Fatal(err)
	}
	q := make(chan Input, 4)
	for _, text := range []string{"hi", "~ping extra", "~away", "~ping"} {
		q <- Input{Text: text}
	}
	close(q)
	fail := errors.New("consumer stopped")
	if err := r.Consume(t.Context(), q, func(_ context.Context, text string) error {
		if text != "pong" {
			t.Fatal("unexpected reply")
		}
		return fail
	}); err != fail {
		t.Fatal("sink error lost", err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	if err := r.Consume(ctx, make(chan Input), func(context.Context, string) error { return nil }); err != context.Canceled {
		t.Fatal(err)
	}
}

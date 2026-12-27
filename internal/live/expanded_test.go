package live

import (
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/preview"
	"strings"
	"testing"
	"time"
)

func TestExpanded(t *testing.T) {
	c := &Chat{channel: "42"}
	router, err := command.New(c.handlers())
	if err != nil {
		t.Fatal(err)
	}
	run := func(user, line string) string {
		_, out, err := router.Dispatch(t.Context(), command.Input{UserID: user, Text: "-" + line})
		if err != nil {
			t.Fatal(line, err)
		}
		return out
	}
	if c.cache.mode() != "" {
		t.Fatal("unknown treated as offline")
	}
	d := preview.ChannelSnapshot{Fetched: time.Now(), Title: "Testing", BroadcasterID: preview.BroadcasterID}
	c.cache.latest.Store(&d)
	if !strings.Contains(run("42", "title"), "Testing") || c.cache.mode() != "Offline" {
		t.Fatal("offline")
	}
	d2 := d
	d2.Stream = &preview.StreamRecord{}
	c.cache.latest.Store(&d2)
	if c.cache.mode() != "Live" {
		t.Fatal("live")
	}
	d3 := d
	d3.Fetched = time.Now().Add(-2 * time.Minute)
	c.cache.latest.Store(&d3)
	if c.cache.mode() != "" {
		t.Fatal("stale")
	}
	if _, _, e := router.Dispatch(t.Context(), command.Input{UserID: "43", Text: "-poll Question yes no"}); e != command.ErrDisabled {
		t.Fatal("owner bypass")
	}
	run("42", "poll Question yes no")
	run("43", "vote 1")
	run("43", "vote 2")
	if !strings.Contains(run("42", "endpoll"), "no 1") {
		t.Fatal("poll")
	}
	run("42", "ttt")
	run("43", "play")
	if !strings.Contains(run("44", "place 2"), "Both seats") {
		t.Fatal("seat stolen")
	}
	for _, cmd := range []string{"commands", "help"} {
		if got := run("42", cmd); !strings.HasSuffix(got, "https://ragegpt-production.up.railway.app/?view=all#commands") {
			t.Fatalf("%s: %s", cmd, got)
		}
	}
	if !strings.Contains(run("42", "help ping"), "-ping") {
		t.Fatal("command lookup")
	}
	if !strings.Contains(run("42", "commands 2"), "2/") {
		t.Fatal("paging")
	}
}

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
		_, out, err := router.Dispatch(t.Context(), command.Input{UserID: user, Text: "?" + line})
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
	for _, n := range strings.Fields(PollNames + " suggest withdraw noticeboard") {
		if allowed(n) {
			t.Error("retired command", n)
		}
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
	if !strings.Contains(run("42", "help ping"), "?ping") {
		t.Fatal("command lookup")
	}
	if !strings.Contains(run("42", "commands 2"), "2/") {
		t.Fatal("paging")
	}
}

func TestViewerHelp(t *testing.T) {
	c := &Chat{channel: "42"}
	router, err := command.New(c.handlers())
	if err != nil {
		t.Fatal(err)
	}
	run := func(line string) string {
		in := command.Input{UserID: "43", Login: "guest", Text: line}
		in.Text = c.guide(t.Context(), in)
		_, out, err := router.Dispatch(t.Context(), in)
		if err != nil {
			t.Fatal(line, err)
		}
		return out
	}
	for line, want := range map[string]string{"?ask secretword": "public text", "?linecount": "messages", "?cookies": "available", "?profile": "shared", "?optin": "incoming", "?weather": "?weather ", "?help mute": "?mute [duration]", "?help reminder": "[@user] [duration]", "?help os": "percentage", "?help song": "track", "?help ping": "Cooldown", "?help trivia": "Offline only"} {
		if got := run(line); !strings.Contains(got, want) || strings.Contains(got, "secretword") {
			t.Errorf("%s: %s", line, got)
		}
	}
	for _, line := range []string{"?cookie @alex", "?profile @alex", "?reminduser @alex 1m hello", "?ping | ?commands", "?unknown"} {
		if got := c.guide(t.Context(), command.Input{UserID: "43", Text: line}); got != line {
			t.Errorf("unexpected redirect %s", got)
		}
	}
	run("?optin ai")
	if got := run("?ask What does YRG mean?"); !strings.Contains(got, "YourRAGE Gang") {
		t.Error(got)
	}
	q := run("?trivia science")
	a := "Jupiter"
	if strings.Contains(q, "smallest") {
		a = "Mercury"
	}
	if got := run("?a " + a); !strings.Contains(got, "P1 1") {
		t.Fatal(q, got)
	}
	if got := run("?score"); !strings.Contains(got, "P1 1") {
		t.Error(got)
	}
	run("?trivia science")
	if got := run("?score"); !strings.Contains(got, "P1 0") {
		t.Error(got)
	}
}

func TestLoreSubmit(t *testing.T) {
	c := &Chat{channel: "42"}
	router, err := command.NewLive(c.handlers())
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range []string{"?loresubmit", "?SubmitLore", "?help loresubmit", "?help submitlore"} {
		_, out, err := router.Dispatch(t.Context(), command.Input{Text: line, UserID: "42"})
		want := "https://ragegpt-production.up.railway.app/#submit-lore"
		if strings.HasPrefix(line, "?help") {
			want = "submission form"
		}
		if err != nil || !strings.Contains(out, want) {
			t.Fatal(line, out, err)
		}
	}
}

func TestSubmitInChat(t *testing.T) {
	var received string
	c := &Chat{channel: "42", SubmitLore: func(text string) string { received = text; return "Queued for review." }}
	router, e := command.NewLive(c.handlers())
	if e != nil {
		t.Fatal(e)
	}
	for _, line := range []string{"?loresubmit 2022 A fan shared the sketch live https://youtu.be/example", "?submitlore 2022 Fan game | A fan shared the sketch live | https://www.youtube.com/watch?v=example&t=12"} {
		received = ""
		_, out, e := router.Dispatch(t.Context(), command.Input{Text: line, UserID: "42", Login: "viewer"})
		_, want, _ := strings.Cut(line, " ")
		if e != nil || received != want || out != "Queued for review." {
			t.Fatal(e, out, received)
		}
	}
}

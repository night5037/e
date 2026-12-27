package preview

import (
	"context"
	"github.com/night5037/e/internal/yrg"
	"strings"
	"testing"
	"time"
)

func TestAssistantRetention(t *testing.T) {
	s, _ := OpenSession("")
	now := time.Now()
	for _, off := range []string{"~optout all", "~optout ai", "forget"} {
		s.Try(context.Background(), "you", "~optin ai", true, true, now)
		m := s.minds["you"]
		if m == nil || s.minds["guest"] != nil {
			t.Fatal("consent")
		}
		for range 10 {
			m.remember(yrg.Cards[0], now)
		}
		if len(m.topics) != 6 {
			t.Fatal("cap")
		}
		m.prune(now.Add(10 * time.Minute))
		if len(m.topics) != 0 {
			t.Fatal("expiry")
		}
		if strings.HasPrefix(off, "~") {
			s.Try(context.Background(), "you", off, true, true, now)
		} else if err := s.Forget("you", "DELETE you"); err != nil {
			t.Fatal(err)
		}
		if s.minds["you"] != nil {
			t.Fatal(off)
		}
	}
}
func TestAssistantMentions(t *testing.T) {
	s, _ := OpenSession("")
	send := func(q string) string { r, _ := s.Try(context.Background(), "you", q, true, true, time.Now()); return r }
	if send("@ragegpt yrg") != "" {
		t.Fatal("before opt-in")
	}
	send("~optin ai")
	for _, line := range []string{"yo @ragegpt yrg", "@ragegpt2 yrg", "@ragegpt ~forgetme", "@RageGPT"} {
		if send(line) != "" {
			t.Fatal(line)
		}
	}
	if !strings.Contains(send("@RageGPT, what does YRG mean?"), "YourRAGE Gang") || !strings.Contains(send("@RageGPT source?"), "gq.com") {
		t.Fatal("missing response")
	}
}

func TestLocalAssistant(t *testing.T) {
	s, _ := OpenSession("")
	send := func(q string) string {
		r, d := s.Try(context.Background(), "you", q, true, true, time.Now())
		return r + d
	}
	if !strings.Contains(send("~ask yrg"), "optin") {
		t.Fatal("missing optin")
	}
	send("~optin ai")
	for q, w := range map[string]string{"~ask what is YRG?": "YourRAGE Gang", "~explain AFK": "away from keyboard", "~rewrite In order to join, utilize the link": "To join, use", "~gpt What is a VOD?": "video on demand"} {
		if got := send(q); !strings.Contains(got, w) {
			t.Errorf("%s gave %s", q, got)
		}
	}
}

func TestPrivateTopics(t *testing.T) {
	s, _ := OpenSession("")
	send := func(u, q string) string { r, _ := s.Try(context.Background(), u, q, true, true, time.Now()); return r }
	send("you", "~optin ai")
	send("guest", "~optin ai")
	send("you", "~ask gyatt")
	if !strings.Contains(send("you", "~summarize recent"), "gyatt") || strings.Contains(send("guest", "~summarize recent"), "gyatt") {
		t.Fatal("cross-profile summary")
	}
	if got := send("you", "~summarize It ended. It ended."); got != "It ended." {
		t.Fatal(got)
	}
}

func TestSharedBudget(t *testing.T) {
	s, _ := OpenSession("")
	n := time.Now()
	run := func(q string) string { r, _ := s.Try(context.Background(), "you", q, true, true, n); return r }
	run("~optin ai")
	for range 6 {
		run("~ask yrg")
		run("@RageGPT yrg")
	}
	run("~optout ai")
	run("~optin ai")
	if run("@RageGPT yrg") != "" || !strings.Contains(run("~ask yrg"), "limit") {
		t.Fatal("limit bypass")
	}
	n = n.Add(time.Minute)
	if !strings.Contains(run("~ask yrg"), "Gang") {
		t.Fatal("not reset")
	}
}

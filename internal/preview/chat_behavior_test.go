package preview

import (
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/command"
)

func testViewer(t *testing.T, p *ChatPeople, user, subject, line string) string {
	t.Helper()
	r, e := command.LiveParse(command.Input{ID: "parent", UserID: user, Login: "user" + user, Text: line})
	if e != nil {
		t.Fatal(line, e)
	}
	if subject == "" {
		subject = user
	}
	r.SubjectID = subject
	if yes, e := p.Allowed(t.Context(), user, subject, r.Command.Name, r.Command.Access == "Opt-in"); e != nil || !yes {
		t.Fatal(line, "not allowed", e)
	}
	out, e := p.Handle(t.Context(), r)
	if e != nil {
		t.Fatal(e)
	}
	return out
}

func TestViewerAway(t *testing.T) {
	p := NewChatPeople(func(string) bool { return true })
	for _, tc := range []struct{ cmd, start, end string }{{"?gn", "user42 is going to sleep heSleep zzz", "user42 woke up Awoken ! sleeping for 1h2m3s"}, {"?afk lunch", "user42 is now afk", "user42 is back! afk for 1h2m3s"}} {
		if got := testViewer(t, p, "42", "", tc.cmd); got != tc.start {
			t.Fatal(got)
		}
		since := p.awayTimers["uid_42"].since
		at := since.Add(time.Hour + 2*time.Minute + 3*time.Second)
		p.Observe("43", true, "", "Offline", at)
		if _, got := p.NextDue(at); got != "" {
			t.Fatal("wrong viewer", got)
		}
		p.Observe("42", true, "", "Offline", at, "first")
		p.Observe("42", true, "", "Offline", at.Add(time.Second), "second")
		if id, got := p.NextDue(at.Add(time.Second)); id != "first" || got != tc.end {
			t.Fatal(id, got)
		}
		if _, got := p.NextDue(at.Add(time.Second)); got != "" {
			t.Fatal("duplicate", got)
		}
		if got := p.setAway("uid_42", "rafk", "", "restored", at.Add(2*time.Second)); !strings.Contains(got, "restored") {
			t.Fatal(got)
		}
		p.Observe("42", true, "", "Offline", at.Add(3*time.Second))
		if id, got := p.NextDue(at.Add(4 * time.Second)); id != "restored" || !strings.Contains(got, "1h2m6s") {
			t.Fatal(id, got)
		}
	}
}

func TestViewerReminders(t *testing.T) {
	p := NewChatPeople(func(string) bool { return true })
	run := func(user, subject, line string) string { return testViewer(t, p, user, subject, line) }
	if got := run("42", "", "?remindme watch replay"); !strings.Contains(got, "?unset 1") {
		t.Fatal(got)
	}
	now := time.Now()
	if _, got := p.NextDue(now); got != "" {
		t.Fatal("early", got)
	}
	p.Observe("42", true, "", "Offline", now, "first")
	if id, got := p.NextDue(now); id != "first" || !strings.Contains(got, "watch replay") {
		t.Fatal(id, got)
	}
	if got := run("42", "43", "?reminder @user43 read chat"); !strings.Contains(got, "?unset 2") {
		t.Fatal(got)
	}
	if got := run("44", "", "?unset #2"); !strings.Contains(got, "No matching") {
		t.Fatal(got)
	}
	if got := run("42", "", "?unset #2"); !strings.Contains(got, "#2 canceled") {
		t.Fatal(got)
	}
	p.Observe("43", true, "", "Offline", time.Now())
	if _, got := p.NextDue(time.Now()); got != "" {
		t.Fatal("canceled", got)
	}
	if got := run("42", "43", "?reminder user43 5m check oven"); !strings.Contains(got, "?unset 3") {
		t.Fatal(got)
	}
	p.Observe("43", true, "", "Offline", time.Now())
	if _, got := p.NextDue(time.Now()); got != "" {
		t.Fatal("timed delivered early", got)
	}
	if id, got := p.NextDue(time.Now().Add(6 * time.Minute)); id != "parent" || !strings.Contains(got, "@user43 • Reminder #3 from user42 • check oven") {
		t.Fatal(id, got)
	}
}

func TestViewerCookies(t *testing.T) {
	path := filepath.Join(t.TempDir(), "ledger.json")
	open := func() *ChatPeople {
		p := NewChatPeople(func(string) bool { return true })
		if e := p.LoadCookies(path); e != nil {
			t.Fatal(e)
		}
		return p
	}
	p := open()
	run := func(user, subject, line string) string { return testViewer(t, p, user, subject, line) }
	for _, id := range []string{"41", "42"} {
		if got := run(id, "43", "?giftcookie @user43"); !strings.Contains(got, "Gifted one cookie to user43") {
			t.Fatal(got)
		}
		if got := run(id, "", "?cookie"); !strings.Contains(got, "cooldown") {
			t.Fatal(got)
		}
	}
	p = open()
	for _, count := range []string{"(1 opened)", "(2 opened)", "(3 opened)"} {
		if got := run("43", "", "?cookie"); !strings.Contains(got, count) {
			t.Fatal(got)
		}
	}
	p = open()
	if got := run("43", "", "?cookie"); !strings.Contains(got, "remaining") {
		t.Fatal(got)
	}
	u := "uid_43"
	next := p.cookies[u].Next
	if got := p.fortune(u, u, "cookie", false, next.Add(-time.Second)); !strings.Contains(got, "1s remaining") {
		t.Fatal(got)
	}
	if got := p.fortune(u, u, "cookie", false, next); !strings.Contains(got, "(4 opened)") {
		t.Fatal(got)
	}
}

func TestChatLedgerRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "counts.json")
	open := func() *ChatPeople {
		p := NewChatPeople(func(string) bool { return true })
		if err := p.LoadLedger(path); err != nil {
			t.Fatal(err)
		}
		return p
	}
	p := open()
	p.Observe("42", true, "", "Offline", time.Now())
	p.Observe("42", true, "", "Live", time.Now())
	testViewer(t, p, "42", "", "?optout profile")
	p = open()
	if ok, _ := p.Allowed(t.Context(), "43", "42", "profile", true); ok {
		t.Fatal("profile optout lost")
	}
	if got := testViewer(t, p, "42", "", "?os"); !strings.Contains(got, "50.0% offline") || !strings.Contains(got, "1 live") {
		t.Fatal(got)
	}
	testViewer(t, p, "42", "", "?optout all")
	p = open()
	if ok, _ := p.Allowed(t.Context(), "42", "42", "ping", false); ok {
		t.Fatal("opt-out lost")
	}
	testViewer(t, p, "42", "", "?optin ping")
	if ok, _ := p.Allowed(t.Context(), "42", "42", "ping", false); !ok {
		t.Fatal("selective opt-in")
	}
	if ok, _ := p.Allowed(t.Context(), "42", "42", "ask", true); ok {
		t.Fatal("overbroad opt-in")
	}
	testViewer(t, p, "42", "", "?optin all")
	if ok, _ := p.Allowed(t.Context(), "42", "42", "ask", true); !ok {
		t.Fatal("opt-in all")
	}
}

func TestReminderNextSpeaker(t *testing.T) {
	for _, recipient := range []string{"user43", "@user43"} {
		p := NewChatPeople(func(string) bool { return true })
		if got := testViewer(t, p, "42", "43", "?reminder "+recipient+" watch replay"); !strings.Contains(got, "?unset 1") {
			t.Fatal(got)
		}
		now := time.Now()
		p.Observe("44", true, "", "Offline", now, "unrelated")
		if _, got := p.NextDue(now); got != "" {
			t.Fatal(got)
		}
		p.Observe("43", true, "", "Offline", now, "correct")
		if id, got := p.NextDue(now); id != "correct" || !strings.Contains(got, "watch replay") {
			t.Fatal(id, got)
		}
		if _, got := p.NextDue(now); got != "" {
			t.Fatal("duplicate", got)
		}
	}
}

func TestLocalConversation(t *testing.T) {
	p := NewChatPeople(func(string) bool { return true })
	for _, tc := range [][2]string{{"who is greg", "Greg"}, {"what year was that", "2025"}, {"tell me more", "2026"}, {"proof", "win.gg"}} {
		if got := testViewer(t, p, "42", "", "?gpt "+tc[0]); !strings.Contains(got, tc[1]) {
			t.Error(tc, got)
		}
	}
	if got := testViewer(t, p, "43", "", "?gpt proof"); strings.Contains(got, "win.gg") {
		t.Fatal("cross-user context")
	}
}

package preview

import (
	"github.com/night5037/e/internal/command"
	"strings"
	"testing"
	"time"
)

func TestTwitchIdentityIsolation(t *testing.T) {
	p := NewChatPeople(func(n string) bool { return true })
	run := func(id, line, target string) string {
		r, e := command.Parse(command.Input{UserID: id, Login: "user" + id, Text: "?" + line})
		if e != nil {
			t.Fatal(line, e)
		}
		r.SubjectID = target
		if r.Command.Name == "block" {
			r.SubjectID = id
			r.PeerID = target
		}
		out, e := p.Handle(t.Context(), r)
		if e != nil {
			t.Fatal(e)
		}
		return out
	}
	for _, id := range []string{"42", "43"} {
		run(id, "optin profile", id)
		run(id, "optin cookies", id)
	}
	run("42", "bio testing", "42")
	run("42", "optout sharing", "42")
	if strings.Contains(run("43", "profile @user42", "42"), "testing") {
		t.Fatal("private profile visible")
	}
	run("42", "optin sharing", "42")
	if !strings.Contains(run("43", "profile @user42", "42"), "testing") {
		t.Fatal("profile missing")
	}
	run("42", "block @user43 profile", "43")
	if ok, _ := p.Allowed(t.Context(), "43", "42", "profile", true); ok {
		t.Fatal("blocked profile visible")
	}
	run("42", "alias pong ping", "42")
	if p.Expand("42", "?pong") != "?ping" || p.Expand("43", "?pong") != "?pong" {
		t.Fatal("cross account shortcut")
	}
	run("42", "optin stats", "42")
	p.Observe("42", true, "", "Offline", time.Now())
	if out := run("42", "linecount", "42"); !strings.Contains(out, "1 messages") {
		t.Fatal(out)
	}
	run("42", "afk lunch", "42")
	p.Observe("42", true, "", "Offline", time.Now())
	if !strings.Contains(run("42", "rafk", "42"), "restored") {
		t.Fatal("restore")
	}
	run("42", "forgetme", "42")
	if p.Tracked("42") || p.Expand("42", "?pong") != "?pong" || p.session.data.Social.Cookies["uid_42"] || !p.session.data.Social.Cookies["uid_43"] {
		t.Fatal("forget failed")
	}
}
func TestPacedNotices(t *testing.T) {
	p := NewChatPeople(func(n string) bool { return true })
	run := func(id, line, target string) string {
		r, e := command.Parse(command.Input{ID: "parent", UserID: id, Login: "user" + id, Text: "?" + line})
		if e != nil {
			t.Fatal(line, e)
		}
		r.SubjectID = target
		out, e := p.Handle(t.Context(), r)
		if e != nil {
			t.Fatal(e)
		}
		return out
	}
	run("42", "remind 1m stretch", "42")
	now := time.Now()
	if id, _ := p.NextDue(now); id != "" {
		t.Fatal("early")
	}
	if id, text := p.NextDue(now.Add(2 * time.Minute)); id != "parent" || !strings.Contains(text, "stretch") {
		t.Fatal(id, text)
	}
	if id, _ := p.NextDue(now.Add(2 * time.Minute)); id != "" {
		t.Fatal("duplicate")
	}
	run("43", "optin incoming", "43")
	run("42", "nextchat @user43 hello", "43")
	if id, _ := p.NextDue(now.Add(time.Second)); id != "" {
		t.Fatal("before chat")
	}
	p.Observe("43", true, "", "Offline", now)
	if _, text := p.NextDue(now.Add(time.Second)); !strings.Contains(text, "user43") || !strings.Contains(text, "hello") {
		t.Fatal(text)
	}
	run("42", "reminduser @user43 1m hello", "43")
	run("43", "optout incoming", "43")
	if id, _ := p.NextDue(now.Add(time.Hour)); id != "" {
		t.Fatal("after opt out")
	}
}

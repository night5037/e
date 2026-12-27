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
		r, e := command.Parse(command.Input{UserID: id, Login: "user" + id, Text: "-" + line})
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
	if p.Expand("42", "-pong") != "-ping" || p.Expand("43", "-pong") != "-pong" {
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
	if p.Tracked("42") || p.Expand("42", "-pong") != "-pong" || p.session.data.Social.Cookies["uid_42"] || !p.session.data.Social.Cookies["uid_43"] {
		t.Fatal("forget failed")
	}
}

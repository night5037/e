package preview

import (
	"encoding/json"
	"strings"
	"testing"
	"time"
)

func TestIdeaReviewAndVotes(t *testing.T) {
	var s ideaState
	submit := func(user, text string) string { return s.command(user, "suggest", []string{text}, time.Now()) }
	notice := func() string { return s.command("guest", "noticeboard", nil, time.Now()) }
	submit("you", "First idea")
	submit("guest", "Second idea")
	if strings.Contains(s.list("guest"), "First") || !strings.Contains(s.list("you"), "Second") || strings.Contains(notice(), "idea") {
		t.Fatal("pending idea visibility")
	}
	for _, action := range []string{"approve", "reject", "remove", "vote"} {
		s.action("guest", action, "2")
	}
	s.command("you", "withdraw", []string{"2"}, time.Now())
	if len(s.Items) != 2 || s.Items[1].Approved || len(s.Items[1].Votes) > 0 {
		t.Fatal("review bypass")
	}
	s.action("you", "approve", "2")
	s.action("you", "approve", "1")
	if !strings.Contains(notice(), "First") {
		t.Fatal("approval order")
	}
	for _, user := range []string{"you", "guest", "guest"} {
		s.action(user, "vote", "1")
	}
	s.command("you", "withdraw", []string{"1"}, time.Now())
	s.action("guest", "remove", "1")
	if !strings.Contains(notice(), "votes 2") {
		t.Fatal(notice())
	}
	raw, e := json.Marshal(s)
	if e != nil {
		t.Fatal(e)
	}
	s = ideaState{}
	if e = json.Unmarshal(raw, &s); e != nil {
		t.Fatal(e)
	}
	if !strings.Contains(notice(), "votes 2") {
		t.Fatal("lost after reload")
	}
	raw, e = json.Marshal(s.export("guest"))
	if e != nil || strings.Contains(string(raw), "First") || !strings.Contains(string(raw), `"votes":[1]`) {
		t.Fatal(string(raw), e)
	}
	s.action("guest", "unvote", "1")
	if !strings.Contains(notice(), "votes 1") {
		t.Fatal("unvote")
	}
	s.action("guest", "vote", "1")
	s.forget("guest")
	if len(s.Items) != 1 || len(s.Items[0].Votes) != 1 || s.Items[0].Votes["guest"] {
		t.Fatal("forget")
	}
	s.action("you", "remove", "1")
	if len(s.Items) != 0 || !strings.Contains(submit("you", "Third"), "#3") {
		t.Fatal("removal or reused ID")
	}
	s.command("you", "withdraw", []string{"3"}, time.Now())
	submit("you", "Fourth")
	s.action("you", "reject", "4")
	if len(s.Items) != 0 {
		t.Fatal("reject or withdraw")
	}
}

func TestIdeaLimits(t *testing.T) {
	var s ideaState
	for _, bad := range []string{"", "?ping", "@you", "https://example.test", "<b>", "\u202e", "a\nb", strings.Repeat("a", 161)} {
		s.command("guest", "suggest", []string{bad}, time.Now())
	}
	if len(s.Items) != 0 {
		t.Fatal("invalid idea accepted")
	}
	for _, idea := range []string{"first idea", "FIRST   IDEA", "two", "three", "four", "five", "six"} {
		s.command("guest", "suggest", []string{idea}, time.Now())
	}
	if len(s.Items) != 5 || s.Items[4].Text != "five" {
		t.Fatal("duplicate or queue cap")
	}
}

func TestReviewThroughSession(t *testing.T) {
	path := t.TempDir() + "/data.json"
	s, _ := OpenSession(path)
	now := time.Now()
	run := func(u, line string) string { r, d := s.Try(t.Context(), u, line, true, true, now); return r + d }
	do := func(u, a string) string { return s.Community(u, a, "1", "", "", "", now).Message }
	if !strings.Contains(run("guest", "?suggest Add a meetup"), "#1") || !strings.Contains(do("guest", "approve"), "Owner only") {
		t.Fatal("approval bypass")
	}
	if !strings.Contains(do("you", "approve"), "published") || !strings.Contains(do("guest", "vote"), "counted") {
		t.Fatal("review")
	}
	s, err := OpenSession(path)
	if err != nil || s.data.Version != 5 {
		t.Fatal("restart", err)
	}
	if !strings.Contains(run("you", "?board"), "votes 1") {
		t.Fatal("missing notice")
	}
	if err = s.Forget("guest", "DELETE guest"); err != nil || strings.Contains(run("you", "?board"), "meetup") {
		t.Fatal("deletion", err)
	}
}

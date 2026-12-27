package quiz

import (
	"net/url"
	"strings"
	"testing"
	"time"
)

var noon = time.Date(2026, 12, 26, 12, 0, 0, 0, time.UTC)

func TestDeck(t *testing.T) {
	seen := map[string]bool{}
	for i := range bank {
		q := &bank[i]
		u, err := url.Parse(q.source)
		if err != nil || u.Scheme != "https" || u.Hostname() == "" || q.clue == "" || q.prompt == "" || q.answer == "" || seen[q.prompt] {
			t.Fatal(i)
		}
		seen[q.prompt] = true
		if !q.accepts(" "+strings.ToUpper(q.answer)+"! ") || q.accepts("maybe "+q.answer) || q.accepts("") {
			t.Fatal(q.answer)
		}
		for _, alias := range q.aliases {
			if !q.accepts(alias) {
				t.Fatal(alias)
			}
		}
	}
}
func TestGeneral(t *testing.T) {
	var s State
	cmd := func(user, name string, args ...string) string { return s.Command(user, name, args, noon) }
	if cmd("other", "trivia") != "" || s.Active(noon) {
		t.Fatal("unexpected user")
	}
	if !strings.Contains(cmd("you", "trivia", "daily"), "Choose") {
		t.Fatal("daily bypass")
	}
	for _, topic := range []string{"science", "geography", "sports", "history", "riddle"} {
		if !strings.Contains(cmd("you", "trivia", topic), topic) {
			t.Fatal(topic)
		}
		q := s.current.q
		if !strings.Contains(cmd("guest", "riddle"), q.prompt) {
			t.Fatal("round was replaced")
		}
		if !strings.Contains(cmd("guest", "hint"), q.clue) || !strings.Contains(cmd("you", "hint"), "Starts") || !strings.Contains(cmd("you", "hint"), "No more") {
			t.Fatal("clues")
		}
		if !strings.Contains(cmd("you", "a", "???"), "Try again") {
			t.Fatal("wrong guess")
		}
		if reply := cmd("guest", "a", strings.Fields(q.answer)...); !strings.Contains(reply, q.source) || !strings.Contains(reply, "Correct") {
			t.Fatal(reply)
		}
		if s.Active(noon) || strings.Contains(cmd("you", "a", q.answer), "Correct") {
			t.Fatal("repeat answer")
		}
	}
	if got := cmd("guest", "score"); !strings.Contains(got, "you 0 • guest 5") {
		t.Fatal(got)
	}
}
func TestVoteAndExpiry(t *testing.T) {
	var s State
	s.Command("guest", "geography", nil, noon)
	for range 2 {
		if got := s.Command("guest", "skip", nil, noon); !strings.Contains(got, "1/2") {
			t.Fatal(got)
		}
	}
	if got := s.Command("you", "skip", nil, noon); !strings.Contains(got, "Skipped") || !strings.Contains(got, "https://") {
		t.Fatal(got)
	}
	s.Command("guest", "riddle", nil, noon)
	if !s.Active(noon.Add(5*time.Minute-time.Second)) || s.Active(noon.Add(5*time.Minute)) {
		t.Fatal("five-minute deadline")
	}
	if got := s.Command("guest", "a", []string{s.current.q.answer}, noon.Add(5*time.Minute)); !strings.Contains(got, "expired") {
		t.Fatal(got)
	}
	if s.points != [2]int{} {
		t.Fatal("points changed")
	}
}
func TestDaily(t *testing.T) {
	var s State
	now := time.Date(2026, 12, 26, 23, 58, 0, 0, time.UTC)
	s.Command("you", "daily", nil, now)
	q := s.current.q
	if q == nil || s.current.daily != "2026-12-26" {
		t.Fatal("no daily")
	}
	for _, name := range []string{"hint", "skip", "trivia", "a"} {
		var args []string
		if name == "a" {
			args = []string{q.answer}
		}
		if got := s.Command("guest", name, args, now); !strings.Contains(got, "-daily") {
			t.Fatal(name, got)
		}
	}
	if got := s.Command("guest", "daily", nil, now.In(time.FixedZone("next", 7200))); !strings.Contains(got, q.prompt) {
		t.Fatal("UTC mismatch")
	}
	s.Command("guest", "a", []string{q.answer}, now)
	if got := s.Command("you", "daily", nil, now); !strings.Contains(got, "closed") {
		t.Fatal(got)
	}
	if s.points != [2]int{0, 1} {
		t.Fatal("incorrect score")
	}
	tomorrow := now.Add(2 * time.Minute)
	s.Command("you", "daily", nil, tomorrow)
	if s.current.q == nil || s.current.q == q {
		t.Fatal("no new challenge")
	}
	if s.Active(tomorrow.Add(5 * time.Minute)) {
		t.Fatal("stale challenge")
	}
	q = s.current.q
	s.Command("you", "daily", nil, tomorrow.Add(6*time.Minute))
	if s.current.q != q {
		t.Fatal("expired daily changed")
	}
	var fresh State
	fresh.Command("you", "daily", nil, now)
	if fresh.Active(tomorrow) {
		t.Fatal("crossed midnight")
	}
	fresh.Command("guest", "daily", nil, now)
	fresh.Command("guest", "skip", nil, now)
	fresh.Command("you", "skip", nil, now)
	if got := fresh.Command("you", "daily", nil, now); !strings.Contains(got, "closed") {
		t.Fatal(got)
	}
}

func TestArchiveGame(t *testing.T) {
	var s State
	n := time.Now()
	if !strings.Contains(s.Command("you", "yrgtrivia", []string{"2018"}, n), "ImDontai") || !strings.Contains(s.Command("guest", "a", []string{"Fortnite"}, n), "_frTAu11j2M") {
		t.Fatal("missing source")
	}
}

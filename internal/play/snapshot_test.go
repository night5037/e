package play

import (
	"regexp"
	"strings"
	"testing"
	"time"
)

func TestPuzzleSnapshots(t *testing.T) {
	var s State
	now := time.Now()
	out := s.Command("you", "hangman", nil, now)
	if !strings.Contains(out, "#h6-_____") || strings.Contains(out, s.clue.word) {
		t.Fatal(out)
	}
	s.clue.word = "level"
	out = s.Command("guest", "letter", []string{"l"}, now)
	if !strings.Contains(out, "#h6l-l___l") || strings.Contains(out, "level") {
		t.Fatal(out)
	}
	s.Command("you", "leavegame", nil, now)
	s.Command("you", "connect4", nil, now)
	s.Command("guest", "play", nil, now)
	out = s.Command("you", "drop", []string{"2"}, now)
	if !regexp.MustCompile("#c0{36}X0{5} ").MatchString(out) {
		t.Fatal(out)
	}
}
func TestPromptVariety(t *testing.T) {
	seen := map[string]bool{}
	for range 45 {
		out := Quick("wouldyourather", nil)
		if out == "" || seen[out] {
			t.Fatal(out)
		}
		seen[out] = true
	}
}

package play

import (
	"slices"
	"strings"
	"testing"
	"time"
)

func TestPuzzles(t *testing.T) {
	var s State
	now := time.Now()
	run := func(u, cmd, arg, want string) {
		t.Helper()
		var a []string
		if arg != "" {
			a = []string{arg}
		}
		if got := s.Command(u, cmd, a, now); !strings.Contains(got, want) {
			t.Fatal(cmd, got, want)
		}
	}
	for length, choices := range bank {
		for _, v := range choices {
			if len(v.word) != length {
				t.Fatal(v)
			}
		}
	}
	run("you", "wordgame", "9", "4 to 8")
	run("you", "wordgame", "6", "6 letters")
	run("guest", "chain", "", "running")
	run("guest", "guess", "short", "6-letter")
	run("guest", "guess", "zzzzzz", "5 misses")
	run("guest", "guess", "zzzzzz", "Already")
	run("you", "guess", strings.ToUpper(s.clue.word), "solved")
	run("guest", "unscramble", "", "Unscramble")
	a, b := []byte(s.clue.word), []byte(s.scrambled)
	slices.Sort(a)
	slices.Sort(b)
	if string(a) != string(b) || s.scrambled == s.clue.word {
		t.Fatal("anagram")
	}
	run("you", "guess", s.clue.word, "solved")
	run("you", "hangman", "", "~letter")
	s.clue.word = "level"
	run("guest", "letter", "L", "l___l")
	run("you", "letter", "e", "le_el")
	run("guest", "letter", "v", "solved")
	run("you", "hangman", "", "~letter")
	s.clue.word = "level"
	for _, l := range []string{"a", "b", "c", "d", "f"} {
		run("guest", "letter", l, "misses")
	}
	run("you", "letter", "g", "Round over")
	run("you", "chain", "", "~associate")
	run("guest", "associate", "river", "1/12")
	run("guest", "associate", "water", "other profile")
	run("you", "associate", "RIVER", "Already")
	run("you", "associate", "water", "2/12")
	now = now.Add(idle)
	run("you", "gameboard", "", "No active")
}
func TestBoards(t *testing.T) {
	var s State
	now := time.Now()
	check := func(u, cmd, arg, want string) {
		t.Helper()
		if got := s.Command(u, cmd, []string{arg}, now); !strings.Contains(got, want) {
			t.Fatal(cmd, got, want)
		}
	}
	check("you", "tictactoe", "", "~play")
	check("guest", "leavegame", "", "participant")
	check("you", "play", "", "Already")
	check("guest", "play", "", "you (X)")
	check("guest", "place", "A1", "Wait")
	check("you", "place", "A0", "through")
	check("you", "place", "a1", "guest (O)")
	check("guest", "place", "A1", "occupied")
	check("guest", "place", "B1", "you (X)")
	check("you", "place", "B2", "guest (O)")
	check("guest", "place", "C1", "you (X)")
	check("you", "place", "C3", "you wins")
	check("you", "gameboard", "", "No active")
	check("you", "connect4", "", "~play")
	check("guest", "play", "", "~drop")
	check("you", "drop", "8", "column")
	for i := 0; i < 3; i++ {
		check("you", "drop", "1", "guest (O)")
		check("guest", "drop", "1", "you (X)")
	}
	check("you", "drop", "1", "Column full")
	for i := 0; i < 2; i++ {
		check("you", "drop", string(rune('2'+i)), "guest (O)")
		check("guest", "drop", "7", "you (X)")
	}
	check("you", "drop", "4", "you wins")
	check("guest", "connect4", "", "~play")
	check("you", "play", "", "guest (X)")
	check("you", "leavegame", "", "ended")
}

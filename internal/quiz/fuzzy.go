package quiz

import (
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

// Only compare complete guesses. Digits and very short answers stay exact so
// unrelated messages like "ok" or "gg" don't win a round.
func near(guess, answer string) bool {
	target := normalized(answer)
	if guess == "" || target == "" {
		return false
	}
	if guess == target {
		return true
	}
	if strings.IndexFunc(guess, unicode.IsDigit) >= 0 || strings.IndexFunc(target, unicode.IsDigit) >= 0 {
		return false
	}
	a, b := []rune(guess), []rune(target)
	if len(a) < 3 || len(b) < 4 {
		return false
	}
	limit := 2
	if len(b) < 5 {
		limit = 1
	}
	if len(a) > len(b)+limit || len(b) > len(a)+limit {
		return false
	}
	prev, row := make([]int, len(b)+1), make([]int, len(b)+1)
	for i := range prev {
		prev[i] = i
	}
	for i, x := range a {
		row[0] = i + 1
		for j, y := range b {
			cost := 1
			if x == y {
				cost = 0
			}
			row[j+1] = min(prev[j]+cost, prev[j+1]+1, row[j]+1)
		}
		prev, row = row, prev
	}
	return prev[len(b)] <= limit
}

// Matches performs a read-only check before ordinary chat can be routed to
// the answer command. The answer is checked again when the command runs.
func (s *State) Matches(text string, now time.Time) bool {
	return s.Active(now) && len(text) <= 180 && utf8.ValidString(text) && s.current.q.accepts(text)
}

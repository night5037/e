package quiz

import (
	"strings"
	"testing"
	"time"
)

func TestFanDeckSources(t *testing.T) {
	seen := map[string]bool{}
	if len(yrgDeck) < 25 {
		t.Fatal("YRG deck too small")
	}
	for _, q := range yrgDeck {
		if seen[q.prompt] || !strings.HasPrefix(q.source, "https://") || !q.accepts(q.answer) {
			t.Errorf("invalid fan card %q %q", q.prompt, q.source)
		}
		seen[q.prompt] = true
	}
}

func TestRotatingTopics(t *testing.T) {
	for _, category := range []string{"geography", "riddle", "sports", "science", "history", "yrgtrivia"} {
		var s State
		seen := map[string]bool{}
		for i := 0; i < 12; i++ {
			if category == "yrgtrivia" {
				s.Command("you", category, nil, noon)
			} else {
				s.Command("you", "trivia", []string{category}, noon)
			}
			q := s.current.q
			if q == nil || seen[q.prompt] {
				t.Fatalf("%s repeated at %d", category, i)
			}
			seen[q.prompt] = true
			if !s.Matches(q.answer, noon) || s.Matches(q.answer, noon.Add(6*time.Minute)) {
				t.Fatal("active detection")
			}
			s.Command("you", "a", []string{q.answer}, noon)
		}
	}
}
func TestSpellingTolerance(t *testing.T) {
	for _, v := range []struct {
		guess, answer string
		good          bool
	}{
		{"jupitr", "Jupiter", true}, {"jupitrx", "Jupiter", true}, {"juptier", "Jupiter", true}, {"jpter", "Jupiter", true}, {"ok", "3", false}, {"1968", "1969", false}, {"8", "18", false}, {"mars", "cars", true}, {"a", "4", false}, {"maybe Jupiter", "Jupiter", false}, {"", "sun", false},
	} {
		if near(normalized(v.guess), v.answer) != v.good {
			t.Error(v)
		}
	}
}

// Package quiz is a session-local two-profile quiz. Its caller serializes
// commands and enforces the offline-only command policy.
package quiz

import (
	"fmt"
	"github.com/night5037/e/internal/yrg"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type round struct {
	q             *question
	until         time.Time
	daily         string
	joined, votes uint8
	clues         int
}

// State needs no initialization. It retains no raw answers or chat history.
type State struct {
	yrgCursor int
	current   round
	points    [2]int
	cursor    int
	finished  string
}

func normalized(raw string) string {
	// Normalize case and separator punctuation, but never accept substrings
	// or silently convert a signed or decimal number into a correct year.
	raw = strings.TrimSpace(strings.ToLower(raw))
	if strings.HasPrefix(raw, "-") || strings.HasPrefix(raw, "+") {
		return ""
	}
	return strings.Join(strings.FieldsFunc(raw, func(r rune) bool { return unicode.IsSpace(r) || unicode.IsPunct(r) }), " ")
}
func (q *question) accepts(raw string) bool {
	if q.topic == "YRG" && strings.HasPrefix(q.answer, "yourra1") {
		return raw == q.answer
	}
	guess := normalized(raw)
	if guess == normalized(q.answer) {
		return true
	}
	for _, alt := range q.aliases {
		if normalized(alt) == guess {
			return true
		}
	}
	return false
}

func (s *State) Active(now time.Time) bool {
	r := s.current
	return r.q != nil && now.Before(r.until) && (r.daily == "" || r.daily == now.UTC().Format(time.DateOnly))
}

func (s *State) score() string {
	return fmt.Sprintf("Quiz session • you %d • guest %d", s.points[0], s.points[1])
}
func (s *State) start(topic string, now time.Time, player uint8) string {
	today := now.UTC().Format(time.DateOnly)
	if s.current.q != nil {
		if s.current.daily != "" && s.current.joined&player == 0 {
			if topic != "daily" {
				return "Daily challenge in progress. Use -daily to join."
			}
			s.current.joined |= player
		}
		return "In progress • " + s.current.q.prompt + " • -a <answer>"
	}
	// A date selects the same card across restarts. Reserve it from casual
	// play so a practice round cannot give away today's answer.
	dailyIndex := int((now.UTC().Unix() / 86400) % int64(len(bank)))
	if dailyIndex < 0 {
		dailyIndex += len(bank)
	}
	r := round{until: now.Add(5 * time.Minute)}
	switch topic {
	case "daily":
		if s.finished >= today {
			return "Daily challenge closed. Next question at midnight UTC."
		}
		r.q = &bank[dailyIndex]
		r.daily = today
		r.joined = player
	default:
		for range bank {
			i := s.cursor
			s.cursor = (s.cursor + 1) % len(bank)
			if i != dailyIndex && (topic == "general" || topic == bank[i].topic) {
				r.q = &bank[i]
				break
			}
		}
		if r.q == nil {
			return "Choose science, geography, sports, history or riddle."
		}
	}
	s.current = r
	label := "Quiz • " + r.q.topic
	if r.daily != "" {
		label = "Daily • " + today + " UTC"
	}
	return label + " • " + r.q.prompt + " • -a <answer> or -hint"
}

func (s *State) finish(result string) string {
	q := s.current.q
	if s.current.daily != "" {
		s.finished = s.current.daily
	}
	s.current = round{}
	return result + " • " + q.answer + " • " + q.source + " • " + s.score()
}

func (s *State) Command(user, name string, args []string, now time.Time) string {
	index := 0
	switch user {
	case "you":
	case "guest":
		index = 1
	default:
		return ""
	}
	player := uint8(1 << index)
	expired := s.current.q != nil && !s.Active(now)
	if expired {
		s.current = round{}
	}
	switch name {
	case "yrgtrivia":
		if s.current.q != nil {
			return "Round in progress • use -a or -hint"
		}
		era := strings.Join(args, " ")
		for range yrg.Cards {
			c := yrg.Cards[s.yrgCursor]
			s.yrgCursor = (s.yrgCursor + 1) % len(yrg.Cards)
			if era != "" && (len(era) != 4 || !strings.HasPrefix(c.Date, era)) {
				continue
			}
			clue := "Check the community terms."
			if c.Date != "" {
				clue = "Archive year • " + c.Date[:4]
			}
			s.current = round{q: &question{topic: "YRG", prompt: c.Question, clue: clue, answer: c.Answer, source: c.URL}, until: now.Add(5 * time.Minute)}
			return "YRG • " + c.Question + " • -a <answer> or -hint"
		}
		return "No card for that year. Try -yrgtrivia 2018."
	case "score":
		return s.score()
	case "trivia":
		topic := "general"
		if len(args) > 0 {
			topic = strings.ToLower(strings.TrimSpace(strings.Join(args, " ")))
		}
		switch topic {
		case "general", "science", "geography", "sports", "history", "riddle":
			return s.start(topic, now, player)
		default:
			return "Choose science, geography, sports, history or riddle."
		}
	case "geography", "riddle", "daily":
		return s.start(name, now, player)
	case "a", "hint", "skip":
	default:
		return ""
	}
	r := &s.current
	if expired {
		return "Quiz expired. Start -trivia or reopen -daily."
	}
	if r.q == nil {
		return "Start -trivia, -geography, -riddle or -daily."
	}
	if r.daily != "" && r.joined&player == 0 {
		return "Use -daily to join today's challenge."
	}
	switch name {
	case "a":
		if len(args) == 0 || strings.TrimSpace(strings.Join(args, " ")) == "" {
			return "Use -a <answer>."
		}
		if !r.q.accepts(strings.Join(args, " ")) {
			return "Try again or use -hint."
		}
		s.points[index]++
		return s.finish("Correct, " + user + "! +1")
	case "hint":
		if r.clues == 0 {
			r.clues++
			return "Clue • " + r.q.clue
		}
		if r.clues == 1 {
			r.clues++
			first, _ := utf8.DecodeRuneInString(r.q.answer)
			return fmt.Sprintf("Clue • Starts with %c, %d characters including spaces.", first, utf8.RuneCountInString(r.q.answer))
		}
		return "No more clues. Use -a <answer> or -skip."
	case "skip":
		r.votes |= player
		if r.votes == 3 {
			return s.finish("Skipped")
		}
		return "Skip votes 1/2 • Waiting for the other profile."
	}
	return ""
}
func (s *State) ResetPoints() { s.points = [2]int{} }

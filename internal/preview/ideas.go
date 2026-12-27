package preview

import (
	"fmt"
	"math"
	"slices"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// The session owns serialization and commits. Approval moves an item to the
// end of the queue, so notice order never depends on the local wall clock.
type ideaState struct {
	Last  int64
	Items []featureIdea
}

type featureIdea struct {
	ID           int64
	Author, Text string
	Submitted    time.Time
	Approved     bool
	Votes        map[string]bool
}

func (s *ideaState) index(value string) int {
	id, err := strconv.ParseInt(strings.TrimSpace(strings.TrimPrefix(value, "#")), 10, 64)
	if err != nil || id < 1 {
		return -1
	}
	return slices.IndexFunc(s.Items, func(i featureIdea) bool { return i.ID == id })
}

func (s *ideaState) command(user, name string, args []string, now time.Time) string {
	if !validUser(user) {
		return "Choose a test profile."
	}
	switch name {
	case "suggest":
		if len(args) != 1 || !safeAwayNote(args[0]) {
			return "Use plain text without mentions or links."
		}
		text := strings.Join(strings.Fields(args[0]), " ")
		if text == "" || utf8.RuneCountInString(text) > 160 || strings.HasPrefix(text, "~") {
			return "Use 1–160 plain characters for your idea."
		}
		if len(s.Items) >= 50 || s.Last == math.MaxInt64 {
			return "Suggestion board full. Ask the owner to review older entries."
		}
		pending := 0
		for _, i := range s.Items {
			if i.Author == user && !i.Approved {
				pending++
			}
			if (i.Author == user || i.Approved) && strings.EqualFold(i.Text, text) {
				return fmt.Sprintf("Already submitted as #%d.", i.ID)
			}
		}
		if pending >= 5 {
			return "You have five pending ideas. Withdraw one or wait for review."
		}
		s.Last++
		s.Items = append(s.Items, featureIdea{ID: s.Last, Author: user, Text: text, Submitted: now.UTC()})
		return fmt.Sprintf("Suggestion #%d pending review. Use ~withdraw %d before approval.", s.Last, s.Last)
	case "withdraw":
		if len(args) == 1 {
			idx := s.index(args[0])
			if idx >= 0 && s.Items[idx].Author == user && !s.Items[idx].Approved {
				s.Items = slices.Delete(s.Items, idx, idx+1)
				return "Suggestion withdrawn."
			}
		}
		return "No matching pending suggestion of yours."
	case "noticeboard":
		for j := len(s.Items) - 1; j >= 0; j-- {
			i := s.Items[j]
			if i.Approved {
				return fmt.Sprintf("Notice #%d • %s • votes %d", i.ID, i.Text, len(i.Votes))
			}
		}
		return "No approved notices yet."
	}
	return "Unknown community command."
}

func (s *ideaState) action(user, action, value string) string {
	if !validUser(user) {
		return "Choose a test profile."
	}
	if user != "you" && action != "vote" && action != "unvote" {
		return "Owner only."
	}
	idx := s.index(value)
	if idx < 0 || user != "you" && !s.Items[idx].Approved {
		return "No matching public idea."
	}
	i := &s.Items[idx]
	switch action {
	case "approve":
		if i.Approved {
			return "Already approved."
		}
		i.Approved = true
		approved := *i
		s.Items = append(slices.Delete(s.Items, idx, idx+1), approved)
		return "Approved and published to the noticeboard."
	case "reject", "remove":
		if (action == "remove") != i.Approved {
			return "Reject pending ideas or remove approved ones."
		}
		s.Items = slices.Delete(s.Items, idx, idx+1)
		if action == "reject" {
			return "Suggestion rejected."
		}
		return "Notice and votes removed."
	case "vote", "unvote":
		if !i.Approved {
			return "Only approved ideas accept votes."
		}
		if action == "unvote" {
			if !i.Votes[user] {
				return "No vote to remove."
			}
			delete(i.Votes, user)
			return "Vote removed."
		}
		if i.Votes[user] {
			return "Already voted for this idea."
		}
		if i.Votes == nil {
			i.Votes = map[string]bool{}
		}
		i.Votes[user] = true
		return "Vote counted."
	}
	return "Unknown suggestion action."
}

func (s *ideaState) list(user string) string {
	if !validUser(user) {
		return "Choose a test profile."
	}
	var lines []string
	for j := len(s.Items) - 1; j >= 0; j-- {
		i := s.Items[j]
		if !i.Approved && user != i.Author && user != "you" {
			continue
		}
		status := "pending review"
		if i.Approved {
			status = fmt.Sprintf("votes %d", len(i.Votes))
			if i.Votes[user] {
				status += " • you voted"
			}
		}
		if i.Author == user {
			status += " • yours"
		}
		lines = append(lines, fmt.Sprintf("#%d • %s • %s", i.ID, status, i.Text))
	}
	if len(lines) == 0 {
		return "No suggestions yet. Try ~suggest Add a monthly meetup."
	}
	return strings.Join(lines, "\n")
}

func (s *ideaState) forget(user string) {
	s.Items = slices.DeleteFunc(s.Items, func(i featureIdea) bool { return i.Author == user })
	for _, i := range s.Items {
		delete(i.Votes, user)
	}
}

func (s *ideaState) export(user string) any {
	type ownIdea struct {
		ID        int64
		Text      string
		Submitted time.Time
		Approved  bool
	}
	own := []ownIdea{}
	votes := []int64{}
	for _, i := range s.Items {
		if i.Author == user {
			own = append(own, ownIdea{i.ID, i.Text, i.Submitted, i.Approved})
		}
		if i.Votes[user] {
			votes = append(votes, i.ID)
		}
	}
	return map[string]any{"submitted": own, "votes": votes}
}

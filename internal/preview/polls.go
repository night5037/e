package preview

import (
	"context"
	"fmt"
	"github.com/night5037/e/internal/command"
	"strings"
	"time"
	"unicode/utf8"
)

// Polls exist only in the offline simulator. @you represents the desktop
// operator. This does not confer privileges in a Twitch channel.
type ballot struct {
	question string
	choices  [2]string
	votes    map[string]int
	end      time.Time
}
type pollState struct {
	active  *ballot
	results string
}

func (p *pollState) close() {
	b := p.active
	var totals [2]int
	for _, option := range b.votes {
		totals[option]++
	}
	p.results = fmt.Sprintf("%s • %s %d • %s %d • %d votes", b.question, b.choices[0], totals[0], b.choices[1], totals[1], len(b.votes))
	p.active = nil
}
func (p *pollState) command(user, name string, args []string, now time.Time) string {
	if p.active != nil && !now.Before(p.active.end) {
		p.close()
	}
	if name == "pollresults" {
		if p.results == "" {
			return "No completed poll yet."
		}
		return p.results
	}
	if name == "poll" {
		if p.active != nil {
			return "A poll is already open."
		}
		if len(args) != 3 {
			return "Use ?poll question choice1 choice2."
		}
		for i, s := range args {
			if !safeAwayNote(s) || strings.TrimSpace(s) == "" || utf8.RuneCountInString(s) > 100 || (i > 0 && utf8.RuneCountInString(s) > 45) {
				return "Keep the question under 101 characters and each choice under 46. No links or mentions."
			}
		}
		if strings.EqualFold(strings.TrimSpace(args[1]), strings.TrimSpace(args[2])) {
			return "Choose two different options."
		}
		p.active = &ballot{args[0], [2]string{args[1], args[2]}, map[string]int{}, now.Add(5 * time.Minute)}
	}
	b := p.active
	if b == nil {
		return "No open poll. Try ?pollresults."
	}
	switch name {
	case "endpoll":
		p.close()
		return p.results
	case "vote":
		if len(args) != 1 || args[0] != "1" && args[0] != "2" {
			return "Use ?vote 1 or ?vote 2."
		}
		_, exists := b.votes[user]
		b.votes[user] = int(args[0][0] - '1')
		if exists {
			return "Vote updated. Only your latest selection counts."
		}
		return "Vote counted."
	}
	return fmt.Sprintf("%s • 1 %s • 2 %s • ?vote 1 or ?vote 2 • %s left", b.question, b.choices[0], b.choices[1], b.end.Sub(now).Round(time.Second))
}

func (s *Session) EnableDesktopPolls() { s.desktopPolls = true }

// NewChatPolls keeps ballots separate from the dashboard. The router
// verifies mode and broadcaster identity again before sending.
func NewChatPolls(owner string) command.Handler {
	var p pollState
	return func(ctx context.Context, r command.Request) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if r.UserID == "" || ((r.Command.Name == "poll" || r.Command.Name == "endpoll") && r.UserID != owner) {
			return "", command.ErrDisabled
		}
		return p.command(r.UserID, r.Command.Name, r.Args, time.Now()), nil
	}
}

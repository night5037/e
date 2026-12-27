package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/play"
	"github.com/night5037/e/internal/quiz"
	"strings"
	"sync"
	"time"
)

const QuizNames = "trivia yrgtrivia a hint skip score geography riddle daily"
const BoardNames = "rps choose wouldyourather wordgame guess hangman letter unscramble chain associate tictactoe connect4 play place drop gameboard leavegame"
const PollNames = "poll vote pollstatus endpoll pollresults"

// Each game table has two seats. IDs never appear in replies and a third
// viewer cannot take either participant's turn.
func gameTable(isQuiz bool) command.Handler {
	var board play.State
	if isQuiz {
		return new(liveQuiz).handler()
	}
	var seats [2]string
	var last time.Time

	return func(ctx context.Context, r command.Request) (string, error) {
		if ctx.Err() != nil || r.UserID == "" || r.Command.Mode != "Offline" {
			return "", command.ErrDisabled
		}
		if out := play.Quick(r.Command.Name, r.Args); out != "" {
			return out, nil
		}
		now := time.Now()
		if now.Sub(last) >= 5*time.Minute {
			board = play.State{}
			seats = [2]string{}
		}
		name := r.Command.Name
		view := name == "gameboard" || name == "score"
		if !view && seats[0] == "" {
			seats[0] = r.UserID
		}
		slot := "you"
		if seats[0] != r.UserID && !view {
			if seats[1] == "" {
				seats[1] = r.UserID
			}
			if seats[1] != r.UserID {
				return "Both seats are taken. Try again after this round.", nil
			}
			slot = "guest"
		}
		if !view {
			last = now
		}
		out := board.Command(slot, name, r.Args, now)
		if !board.InProgress() {
			seats = [2]string{}
		}
		return labelPlayers(out), nil
	}
}

func labelPlayers(out string) string {
	// Quiz content can address "you" or mention a guest in a question.
	// Only replace score/turn labels in status messages.
	if strings.HasPrefix(out, "Quiz • ") || strings.HasPrefix(out, "Daily • ") || strings.HasPrefix(out, "Daily completed") || strings.HasPrefix(out, "In progress • ") || strings.HasPrefix(out, "YRG • ") || strings.HasPrefix(out, "Clue • ") {
		return out
	}

	words := strings.Fields(out)
	for i, w := range words {
		plain := strings.Trim(w, ".,!?•:()")
		if plain == "you" || plain == "guest" {
			label := "P1"
			if plain == "guest" {
				label = "P2"
			}
			words[i] = strings.Replace(w, plain, label, 1)
		}
	}
	return strings.ReplaceAll(strings.Join(words, " "), "profile", "player")
}

// The listener checks plain messages concurrently with the command worker.
// Each category has its own cursor. Switching from a riddle to geography
// does not replace either puzzle or repeatedly return the same riddle.
type liveQuiz struct {
	mu         sync.Mutex
	rounds     map[string]*liveRound
	focus      string
	lastScore  string
	scoreUntil time.Time
}
type liveRound struct {
	q      quiz.State
	host   string
	skipID string
}

func (c *Chat) MatchQuiz(text string, now time.Time) bool {
	q := &c.quiz
	q.mu.Lock()
	defer q.mu.Unlock()
	return q.match(text, now) != ""
}

func (q *liveQuiz) match(text string, now time.Time) string {
	if r := q.rounds[q.focus]; r != nil && r.q.Matches(text, now) {
		return q.focus
	}
	for _, key := range []string{"trivia", "yrgtrivia", "geography", "riddle", "daily", "bonus"} {
		if r := q.rounds[key]; r != nil && r.q.Matches(text, now) {
			return key
		}
	}
	return ""
}

func (q *liveQuiz) handler() command.Handler {
	return func(ctx context.Context, r command.Request) (string, error) {
		if ctx.Err() != nil || r.UserID == "" || r.Command.Mode != "Offline" {
			return "", command.ErrDisabled
		}
		q.mu.Lock()
		defer q.mu.Unlock()
		now := time.Now()
		name := r.Command.Name
		if q.rounds == nil {
			q.rounds = map[string]*liveRound{}
		}
		switch name {
		case "trivia", "yrgtrivia", "geography", "riddle", "daily":
			q.focus = name
		case "score":
			if now.Before(q.scoreUntil) {
				return q.lastScore, nil
			}
		case "a":
			if key := q.match(strings.Join(r.Args, " "), now); key != "" {
				q.focus = key
			}
		}
		if q.focus == "" {
			q.focus = "trivia"
		}
		round := q.rounds[q.focus]
		if round == nil {
			round = &liveRound{}
			q.rounds[q.focus] = round
		}
		if !round.q.Active(now) {
			round.host = r.UserID
			round.skipID = ""
			round.q.ResetPoints()
		}
		// P1 is the starter, P2 is the rest of chat. No spectator gets
		// locked out simply because another viewer asked for a hint.
		slot := "you"
		if round.host != r.UserID {
			slot = "guest"
		}
		if name == "skip" {
			if round.skipID == "" {
				round.skipID = r.UserID
			}
			if round.skipID == r.UserID {
				slot = "you"
			} else {
				slot = "guest"
			}
		}
		if q.focus == "daily" && round.q.Active(now) && (name == "a" || name == "hint" || name == "skip") {
			round.q.Command(slot, "daily", nil, now)
		}
		active := round.q.Active(now)
		out := round.q.Command(slot, name, r.Args, now)
		if name == "daily" && strings.Contains(out, "Daily challenge closed") {
			q.focus = "bonus"
			if q.rounds["bonus"] == nil {
				q.rounds["bonus"] = &liveRound{}
			}
			round = q.rounds["bonus"]
			if !round.q.Active(now) {
				round.host = r.UserID
				round.skipID = ""
				round.q.ResetPoints()
			}
			out = "Daily completed • Bonus round • " + round.q.Command("you", "trivia", nil, now)
		}
		if round.q.Active(now) {
			q.lastScore = ""
			q.scoreUntil = time.Time{}
		} else if active {
			q.lastScore = labelPlayers(round.q.Command("you", "score", nil, now))
			q.scoreUntil = now.Add(5 * time.Minute)
		}
		out = labelPlayers(out)
		out = strings.NewReplacer("-a <answer>", "type your answer", "use -a or -hint", "type your answer or use -hint", "other player", "another viewer").Replace(out)
		return out, nil
	}
}

package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/play"
	"github.com/night5037/e/internal/quiz"
	"strings"
	"time"
)

const QuizNames = "trivia yrgtrivia a hint skip score geography riddle daily"
const BoardNames = "rps choose wouldyourather wordgame guess hangman letter unscramble chain associate tictactoe connect4 play place drop gameboard leavegame"
const PollNames = "poll vote pollstatus endpoll pollresults"

// Each game table has two seats. IDs never appear in replies and a third
// viewer cannot take either participant's turn.
func gameTable(isQuiz bool) command.Handler {
	var board play.State
	var q quiz.State
	var seats [2]string
	var last time.Time
	var finalScore string
	return func(ctx context.Context, r command.Request) (string, error) {
		if ctx.Err() != nil || r.UserID == "" || r.Command.Mode != "Offline" {
			return "", command.ErrDisabled
		}
		if out := play.Quick(r.Command.Name, r.Args); out != "" {
			return out, nil
		}
		now := time.Now()
		if now.Sub(last) >= 5*time.Minute {
			finalScore = ""
			board = play.State{}
			q = quiz.State{}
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
		var out string
		if isQuiz {
			active := q.Active(now)
			if name == "score" && !active && finalScore != "" {
				return finalScore, nil
			}
			out = q.Command(slot, name, r.Args, now)
			if q.Active(now) {
				finalScore = ""
			} else if active {
				finalScore = strings.NewReplacer("you ", "P1 ", "guest ", "P2 ").Replace(q.Command("you", "score", nil, now))
			}
			if !q.Active(now) && !view {
				seats = [2]string{}
				q.ResetPoints()
			}
		} else {
			out = board.Command(slot, name, r.Args, now)
			if !board.InProgress() {
				seats = [2]string{}
			}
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
		return strings.ReplaceAll(strings.Join(words, " "), "profile", "player"), nil
	}
}

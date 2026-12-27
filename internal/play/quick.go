package play

import (
	"math/rand/v2"
	"strings"
	"unicode"
)

// Quick games have no points, wagers, inventory or persistent state.
func Quick(name string, args []string) string {
	switch name {
	case "rps":
		if len(args) != 1 {
			return "Use -rps rock, paper or scissors."
		}
		moves := []string{"rock", "paper", "scissors"}
		for i, m := range moves {
			if strings.EqualFold(m, args[0]) {
				j := rand.IntN(3)
				return "RageGPT chose " + moves[j] + " • " + []string{"Tie!", "You win!", "I win!"}[(i-j+3)%3]
			}
		}
		return "Choose rock, paper or scissors."
	case "choose":
		parts := strings.Split(strings.Join(args, " "), ",")
		if len(parts) < 2 || len(parts) > 10 {
			return "Use 2–10 choices separated by commas."
		}
		for i, v := range parts {
			v = strings.TrimSpace(v)
			if v == "" || len(v) > 45 || strings.IndexFunc(v, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) && r != ' ' && r != '-' }) >= 0 {
				return "Use short choices with letters, digits, spaces or hyphens."
			}
			parts[i] = v
		}
		return "My pick • " + parts[rand.IntN(len(parts))]
	case "wouldyourather":
		options := []string{"Play one game with 2018 Rage or sit in on a 2021 Rust stream?", "Watch a whole stream from Creed’s POV or let chat pick every game?", "Bring back the old intro or the no-facecam horror streams?", "Join a Dream Con basketball game or a FaZe house challenge?", "Spend a day with the pups or direct a Caretakers episode?"}
		return "Would you rather • " + options[rand.IntN(len(options))]
	}
	return ""
}

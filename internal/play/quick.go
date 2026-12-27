package play

import (
	"math/rand/v2"
	"strings"
	"sync/atomic"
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
		i := questionIndex.Add(1) - 1
		return "Would you rather • " + dilemmas[i%uint64(len(dilemmas))]
	}
	return ""
}

var questionIndex atomic.Uint64
var dilemmas = []string{
	"Play one game with 2018 Rage or sit in on a 2021 Rust stream?",
	"Watch a whole stream from Creed’s POV or let chat pick every game?",
	"Bring back the old intro or the no-facecam horror streams?",
	"Join a Dream Con basketball game or a FaZe house challenge?",
	"Spend a day with the pups or direct a Caretakers episode?",
	"Lose your jump shot or your aim for a month?",
	"Play a horror game alone at 3 AM or read every old tweet on stream?",
	"Have chat choose your haircut or your fit for a week?",
	"Win a 1v1 against your favorite player off camera or hit a buzzer beater on stream?",
	"Watch a lost YRG stream or see next year's funniest clip early?",
	"Run a mile every time you lose or eat a lemon every time you win?",
	"Get perfect ping with 30 FPS or 240 FPS with constant lag?",
	"Have subtitles for every dog or a rewind button for every conversation?",
	"Play every game with inverted controls or without audio?",
	"Be the best singer in a room of dancers or the best dancer in a room of singers?",
	"Spend a year in a time loop or skip a year and keep the memories?",
	"Know the answer to every question or be able to explain anything perfectly?",
	"Travel anywhere for free by bus or get one free flight each year?",
	"Have a soundtrack that follows you around or a laugh track that plays at the wrong time?",
	"Never need to charge your phone or never lose your keys?",
	"Eat breakfast for every meal or dinner for every meal?",
	"Have one extra hour a day or one extra day each month?",
	"Learn a language overnight or master an instrument overnight?",
	"Live above your favorite restaurant or next to your favorite arena?",
	"Get a custom emote on every channel or design the next YRG merch drop?",
	"Be a legendary editor or a legendary commentator?",
	"Survive a week in Minecraft or one round of Fall Guys in real life?",
	"Play with no minimap or no health bar?",
	"Have the fastest car in a racing game or the best defense in a sports game?",
	"Compete in a cooking show with Rage or coach his basketball team?",
	"Have a full-time chef or a full-time driver?",
	"Only watch movie trailers or only see the final scene?",
	"Swap voices with your favorite streamer or swap wardrobes?",
	"Always know the score before a game or never see spoilers again?",
	"Play your favorite game for the first time again or get its sequel today?",
	"Have every stream start on time or have every VOD saved forever?",
	"Pick a stream guest or choose the next challenge?",
	"Spend a weekend on a boat with no signal or in a cabin with no electricity?",
	"Have amazing handwriting or perfect memory for names?",
	"Join a giant hide-and-seek game or a citywide scavenger hunt?",
	"Be able to pause a live game for five seconds or replay one move per match?",
	"Play in a packed stadium or sit courtside at the finals?",
	"Have unlimited storage or unlimited battery?",
	"Let chat name your next pet or let your pet pick your next meal?",
	"Sing every message you send or dance every time you get a notification?",
	"Never wait in line again or always find the perfect parking spot?",
	"Know the backstory of every meme or predict tomorrow’s biggest trend?",
	"Only watch streams live or only watch edited highlights?",
	"See the funniest deleted clip or the full story behind a vaulted phrase?",
	"Choose a horror stream with no lights or a cooking stream with no recipes?",
}

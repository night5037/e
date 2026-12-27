// Package play runs one shared, in-memory activity per simulator session.
// The caller serializes commands under the channel lock.
package play

import (
	"fmt"
	"math/rand/v2"
	"strings"
	"time"
)

const idle = 10 * time.Minute

type prompt struct{ word, hint string }

var bank = map[int][]prompt{
	4: {{"echo", "A sound that comes back"}, {"dawn", "Where night meets morning"}, {"mask", "A face cover"}, {"glow", "Soft light"}},
	5: {{"orbit", "A repeating path around a body"}, {"crane", "A bird or a lifting machine"}, {"prism", "Glass that splits light into colors"}, {"cloud", "A sky shape made of droplets"}},
	6: {{"signal", "A message sent across a distance"}, {"mirror", "It returns your reflection"}, {"anchor", "It keeps a boat in place"}, {"island", "Land surrounded by water"}},
	7: {{"lantern", "Portable light with a protective case"}, {"compass", "A tool that points north"}, {"thunder", "The sound after lightning"}, {"rainbow", "A colorful arc after rain"}},
	8: {{"keyboard", "A row of keys for typing"}, {"mountain", "A high natural peak"}, {"baseball", "A sport played on a diamond"}, {"snowfall", "Winter flakes coming down"}},
}

type State struct {
	kind, host, guest string
	active            time.Time
	clue              prompt
	scrambled         string
	seen              map[string]bool
	last, previous    string
	misses            int
	cells             [6][7]byte
	moves             int
}

func valid(s string) bool {
	if len(s) < 1 || len(s) > 24 {
		return false
	}
	for _, v := range s {
		if v < 'a' || v > 'z' {
			return false
		}
	}
	return true
}
func (s *State) finish(message string) string { *s = State{}; return message }
func (s *State) board() bool                  { return s.kind == "tictactoe" || s.kind == "connect4" }
func (s *State) Command(user, name string, args []string, now time.Time) string {
	if out := Quick(name, args); out != "" {
		return out
	}
	if user != "you" && user != "guest" {
		return "Choose a test profile."
	}
	if s.kind != "" && !now.Before(s.active.Add(idle)) {
		*s = State{}
	}
	input := ""
	if len(args) > 0 {
		input = strings.ToLower(args[0])
	}
	switch name {
	case "wordgame", "hangman", "unscramble", "chain", "tictactoe", "connect4":
		if s.kind != "" {
			return "A game is running. Use ?gameboard or ?leavegame."
		}
		length := 5
		if name == "wordgame" && len(args) != 0 {
			if len(input) != 1 || input[0] < '4' || input[0] > '8' {
				return "Choose a word length from 4 to 8."
			}
			length = int(input[0] - '0')
		}
		*s = State{kind: name, host: user, active: now, seen: map[string]bool{}}
		if s.board() {
			return s.show()
		}
		if name == "chain" {
			return "Word association • start with ?associate river. Alternate profiles, no repeats. Reach 12 together."
		}
		choices := bank[length]
		s.clue = choices[rand.IntN(len(choices))]
		if name == "unscramble" {
			letters := []byte(s.clue.word)
			rand.Shuffle(len(letters), func(i, j int) { letters[i], letters[j] = letters[j], letters[i] })
			if string(letters) == s.clue.word {
				letters = append(letters[1:], letters[0])
			}
			s.scrambled = string(letters)
		}
		return s.show()
	}
	if s.kind == "" {
		return "No active game. Try ?wordgame, ?chain or ?ttt."
	}
	switch name {
	case "gameboard":
		return s.show()
	case "leavegame":
		if user != s.host && user != s.guest {
			return "Only a participant can end this round."
		}
		return s.finish(user + " ended the game.")
	case "play":
		if !s.board() {
			return "Join the shared puzzle directly. " + s.show()
		}
		if user == s.host || s.guest != "" {
			return "Already seated. " + s.show()
		}
		s.guest = user
		s.active = now
		return s.show()
	case "place", "drop":
		if !s.board() {
			return s.show()
		}
		return s.move(user, name, input, now)
	case "guess", "letter", "associate":
		if s.board() || s.kind == "chain" && name != "associate" || s.kind != "chain" && name == "associate" || name == "letter" && s.kind != "hangman" {
			return s.show()
		}
		if !valid(input) {
			return "Use 1–24 English letters."
		}
		if s.seen[input] {
			return "Already tried. " + s.show()
		}
		if s.kind == "chain" {
			if user == s.previous {
				return "Let the other profile continue."
			}
			s.last = input
			s.previous = user
		} else if name == "letter" {
			if len(input) != 1 {
				return "Use ?letter with one English letter."
			}
			if !strings.Contains(s.clue.word, input) {
				s.misses++
			}
		} else {
			if len(input) != len(s.clue.word) {
				return fmt.Sprintf("Guess a %d-letter word.", len(s.clue.word))
			}
			if input == s.clue.word {
				return s.finish(user + " solved it • " + input)
			}
			s.misses++
		}
		s.seen[input] = true
		s.active = now
		if user != s.host {
			s.guest = user
		}
		if s.kind == "chain" {
			if len(s.seen) >= 12 {
				return s.finish("The team connected 12 different words!")
			}
			return s.show()
		}
		if s.misses >= 6 {
			return s.finish("Round over • " + s.clue.word)
		}
		if s.kind == "hangman" && s.mask() == s.clue.word {
			return s.finish(user + " solved it • " + s.clue.word)
		}
		return s.show()
	}
	return ""
}
func (s *State) mask() string {
	result := []byte(s.clue.word)
	for i, v := range result {
		if s.kind == "hangman" && s.seen[string(v)] || s.kind == "wordgame" && i < min(s.misses, len(result)-1) {
			continue
		}
		result[i] = '_'
	}
	return string(result)
}
func (s *State) show() string {
	left := fmt.Sprintf(" • %d misses left", 6-s.misses)
	switch s.kind {
	case "chain":
		if s.last == "" {
			return "Start with ?associate <word>."
		}
		next := "guest"
		if s.previous == "guest" {
			next = "you"
		}
		return fmt.Sprintf("%d/12 • %s • %s next with ?associate <word>", len(s.seen), s.last, next)
	case "wordgame":
		return fmt.Sprintf("Clue trail • %s • %d letters • %s • ?guess <word>", s.clue.hint, len(s.clue.word), s.mask()) + left
	case "hangman":
		letters := ""
		for ch := 'a'; ch <= 'z'; ch++ {
			if s.seen[string(ch)] {
				letters += string(ch)
			}
		}
		return "Letter puzzle • " + s.mask() + " • ?letter <letter> or ?guess <word>" + left + " • " + snapshotURL + fmt.Sprintf("h%d%s-%s", 6-s.misses, letters, s.mask())
	case "unscramble":
		return "Unscramble " + s.scrambled + " • " + s.clue.hint + " • ?guess <word>" + left
	}
	return s.grid()
}
func (s *State) InProgress() bool { return s.kind != "" }

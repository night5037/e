// Package retrieval ranks reviewed topics locally. It never generates facts.
package retrieval

import (
	"slices"
	"strings"
	"unicode"
)

type Topic struct{ Key, Tags string }

func tokens(s string) []string {
	return strings.FieldsFunc(strings.ToLower(s), func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsDigit(r) })
}

// Rank requires all substantive terms, including dates and names.
// Direct key matches outrank broad tags. Equal scores preserve editorial order.
func Rank(query string, topics []Topic) []int {
	words := map[string]bool{}
	for _, w := range tokens(query) {
		switch w {
		case "what", "when", "who", "is", "are", "did", "does", "do", "tell", "me", "the", "a", "an", "about", "was", "in", "on", "mean", "means", "of", "stand", "for", "how", "where", "to", "and", "with", "join", "joined", "explain", "please", "s", "it", "that", "happen":
			continue
		}
		words[w] = true
	}
	if len(words) > 1 {
		delete(words, "yourrage")
		delete(words, "rage")
	}
	if len(words) == 0 {
		return nil
	}
	var keyHits, other []int
	for i, t := range topics {
		terms := tokens(t.Key + " " + t.Tags)
		ok := true
		for w := range words {
			if !slices.Contains(terms, w) {
				ok = false
				break
			}
		}
		if !ok {
			continue
		}
		if words[strings.ToLower(t.Key)] || strings.EqualFold(query, t.Key) {
			keyHits = append(keyHits, i)
		} else {
			other = append(other, i)
		}
	}
	return append(keyHits, other...)
}

package yrg

import (
	"github.com/night5037/e/internal/retrieval"
	"strings"
	"unicode"
)

// Only use this fallback for finding cards. A nearby search hit cannot
// verify a claim, and must never substitute for a named source.
func conversational(q string) []Card {
	q = strings.ToLower(q)
	q = strings.NewReplacer("chair bounce", "chairbounce", "face reveal", "facecam", "face cam", "facecam", "no cam", "nocam", "d rose", "drose", "your rage", "yourrage", "pit bulls", "pits", "kai cenat", "kai", "flightreacts", "flight", "im dontai", "imdontai", "your knees", "knees", "faze clan", "faze", "gyattt", "gyatt").Replace(q)
	terms := strings.FieldsFunc(q, func(r rune) bool { return !unicode.IsLetter(r) && !unicode.IsNumber(r) })
	words := terms[:0]
	for _, term := range terms {
		switch term {
		case "can", "could", "you", "give", "us", "some", "more", "details", "story", "stories", "behind", "backstory", "first", "time", "his", "him", "he", "her", "they", "their", "again", "exactly", "really", "from", "happened", "thing", "thingy", "stuff", "called", "like", "name", "names", "why", "clip", "clips", "video", "videos", "ever", "get", "got", "whats", "whos", "wheres", "lol", "bro", "pls", "yo", "any", "lore", "started", "start", "come", "came", "original", "using", "use", "show", "used", "calledit", "chat", "remember", "those", "these", "couldnt", "all", "know":
			continue
		}
		words = append(words, term)
	}
	if len(words) == 0 {
		return nil
	}
	topics := make([]retrieval.Topic, len(Archive))
	for i, c := range Archive {
		topics[i] = retrieval.Topic{Key: c.Key, Tags: c.Tags + " " + c.Date + " " + c.Text}
	}
	var hits []Card
	for _, i := range retrieval.Rank(strings.Join(words, " "), topics) {
		hits = append(hits, Archive[i])
	}
	return hits
}

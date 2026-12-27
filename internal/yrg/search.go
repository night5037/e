package yrg

import (
	"github.com/night5037/e/internal/retrieval"
	"strings"
)

func Find(q string) []Card {
	topics := make([]retrieval.Topic, len(Cards))
	for i, c := range Cards {
		topics[i] = retrieval.Topic{Key: c.Key, Tags: c.Tags + " " + c.Date}
	}
	var hits []Card
	for _, i := range retrieval.Rank(q, topics) {
		hits = append(hits, Cards[i])
	}
	return hits
}
func Cite(c Card) string {
	label := c.Key
	if c.Date != "" {
		label += " • " + c.Date
	}
	return label + " • " + c.Text + " • " + c.URL
}

const Missing = "I couldn’t verify that in the YRG archive. Try ~loresearch yrg."

func Lookup(name, q string) string {
	if name == "pit" {
		q = "pit " + q
	}
	for _, c := range Cards {
		if strings.HasPrefix(c.Key, "yourra1") && strings.EqualFold(q, c.Key) && q != c.Key {
			return "Emote case matters. Try " + c.Key + "."
		}
	}
	hits := Find(q)
	var keys []string
	for _, c := range hits {
		switch name {
		case "dictionary":
			if !strings.Contains(" "+c.Tags+" ", " term ") {
				continue
			}
		case "source":
			if !strings.EqualFold(c.Key, q) {
				continue
			}
		case "loresearch":
			keys = append(keys, c.Key)
			continue
		}
		return Cite(c)
	}
	if len(keys) > 0 {
		return "Try ~lore with • " + strings.Join(keys[:min(10, len(keys))], " • ")
	}
	return Missing
}

// Voice uses authored answers and never speaks on the streamer's behalf.
func Voice(q string) string {
	switch strings.ToLower(strings.Trim(q, " ?!.")) {
	case "who are you", "are you rage", "are you yourrage":
		return "I’m RageGPT, a fan-made YRG bot. I don’t speak for Rage."
	case "hi", "yo", "hey", "help":
		return "Yo YRG • Try asking what YRG means or when Rage joined FaZe."
	}
	return Lookup("lore", q)
}

package yrg

import (
	"github.com/night5037/e/internal/retrieval"
	"slices"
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
	if name == "throwback" || name == "thisday" || name == "era" || name == "timeline" || name == "collabs" {
		return history(name, q)
	}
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

// Publication dates are not evidence of the day an event occurred.
func history(name, q string) string {
	var results []Card
	switch name {
	case "throwback", "era", "thisday":
		for _, c := range Cards {
			if c.Date == "" {
				continue
			}
			if name == "thisday" {
				if !strings.HasPrefix(c.URL, video) || len(c.Date) != 10 || c.Date[5:] != q {
					continue
				}
			} else if q != "" && !strings.HasPrefix(c.Date, q) {
				continue
			}
			results = append(results, c)
		}
	case "timeline", "collabs":
		for _, c := range Find(q) {
			if name == "collabs" && !strings.Contains(" "+c.Tags+" ", " collab ") {
				continue
			}
			if c.Date != "" {
				results = append(results, c)
			}
		}
	}
	if len(results) == 0 {
		return Missing
	}
	slices.SortStableFunc(results, func(a, b Card) int { return strings.Compare(a.Date, b.Date) })
	if len(results) == 1 || name == "throwback" || name == "collabs" {
		return Cite(results[0])
	}
	var labels []string
	for _, c := range results {
		labels = append(labels, c.Date+" "+c.Key)
	}
	return strings.Join(labels, " → ") + " • ~source <key> for evidence"
}

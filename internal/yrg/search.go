package yrg

import (
	"github.com/night5037/e/internal/retrieval"
	"slices"
	"strings"
)

func Find(q string) []Card {
	for _, c := range Archive {
		if strings.EqualFold(c.Key, q) && c.Key != "" && strings.Contains(c.Key, "-") {
			return []Card{c}
		}
	}
	topics := make([]retrieval.Topic, len(Archive))
	for i, c := range Archive {
		topics[i] = retrieval.Topic{Key: c.Key, Tags: c.Tags + " " + c.Date}
	}
	var hits []Card
	for _, i := range retrieval.Rank(q, topics) {
		hits = append(hits, Archive[i])
	}
	if len(hits) == 0 {
		return conversational(q)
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

const Missing = "I couldn’t verify that in the YRG archive. Try ?era 2021 or submit a source at https://ragegpt-production.up.railway.app/#submit-lore"

func Lookup(name, q string) string {
	if name == "throwback" || name == "thisday" || name == "era" || name == "timeline" || name == "collabs" {
		return history(name, q)
	}
	if name == "source" {
		for _, c := range Archive {
			if strings.EqualFold(c.Key, q) {
				return Cite(c)
			}
		}
		return Missing
	}
	if name == "pit" {
		q = "pit " + q
	}
	for _, c := range Archive {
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
		return "Try ?lore with • " + strings.Join(keys[:min(10, len(keys))], " • ")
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
		for _, c := range Archive {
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
		if len(labels) == 10 {
			break
		}
		labels = append(labels, c.Date+" "+c.Key)
	}
	return strings.Join(labels, " → ") + " • ?source <key> for evidence"
}

// Check only certifies explicit reviewed propositions. A keyword hit alone
// never proves a claim, especially one with a negation or an extra date.
func Check(q string) string {
	claim := strings.ToLower(strings.Trim(strings.Join(strings.Fields(q), " "), " .!?"))
	switch claim {
	case "yrg stands for yourrage gang", "yrg means yourrage gang":
		return "Supported • " + Lookup("source", "yrg")
	case "rage invented gyatt", "yourrage invented gyatt", "who invented gyatt", "gyatt":
		return "Origin uncertain • " + Lookup("source", "gyatt")
	case "rage joined faze in 2023", "yourrage joined faze in 2023", "faze announced yourrage in 2023":
		return "Supported • " + Lookup("source", "faze")
	}
	for _, c := range Archive {
		if strings.TrimSuffix(strings.ToLower(c.Text), ".") == claim {
			return "Matches the archive • " + Cite(c)
		}
	}
	if hits := Find(q); len(hits) > 0 {
		return "Unverified claim. Related evidence • " + Cite(hits[0])
	}
	return "Unverified. No matching evidence in the reviewed archive."
}

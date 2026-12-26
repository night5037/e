package preview

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type emoteMatch struct {
	provider, id, url string
	animated          bool
}
type emoteIndex map[string][]emoteMatch

func (s *Session) catalogEmotes(name string, args []string, now time.Time) string {
	arg := ""
	if len(args) > 0 {
		arg = args[0]
	}
	switch name {
	case "globalemotes":
		var count int
		var ok bool
		switch strings.ToLower(arg) {
		case "7tv", "seventv":
			e := s.seven.Entries(now, true)
			count, ok = len(e), e != nil
		case "bttv":
			e := s.better.Entries(now, true)
			count, ok = len(e), e != nil
		case "ffz":
			e := s.franker.Entries(now, true)
			count, ok = len(e), e != nil
		default:
			return "Choose 7tv, bttv or ffz."
		}
		if !ok {
			return "Refresh global emotes for " + arg + " in the dashboard."
		}
		return fmt.Sprintf("%s • %d global emotes", arg, count)
	case "emote", "emoteid", "emotelink", "emotesearch":
	default:
		if arg != "" && !strings.EqualFold(arg, Channel) {
			return "Channel sets are available for yourragegaming only."
		}
	}
	idx := emoteIndex{}
	var missing []string
	a := s.seven.Entries(now, false)
	if a == nil {
		missing = append(missing, "7TV")
	}
	for _, e := range a {
		idx[e.Name] = append(idx[e.Name], emoteMatch{"7TV", e.ID, e.URL, e.Animated})
	}
	b := s.better.Entries(now, false)
	if b == nil {
		missing = append(missing, "BTTV")
	}
	for _, e := range b {
		idx[e.Name] = append(idx[e.Name], emoteMatch{"BTTV", e.ID, e.URL, e.Animated})
	}
	f := s.franker.Entries(now, false)
	if f == nil {
		missing = append(missing, "FFZ")
	}
	for _, e := range f {
		idx[e.Name] = append(idx[e.Name], emoteMatch{"FFZ", e.ID, e.URL, e.Animated})
	}
	t := s.twitchEntries(now)
	if t == nil {
		missing = append(missing, "Twitch")
	}
	for _, e := range t {
		idx[e.Name] = append(idx[e.Name], emoteMatch{"Twitch", e.ID, e.URL, e.Animated})
	}
	switch name {
	case "emote", "emoteid", "emotelink":
		if len(idx[arg]) == 0 {
			return s.potat.Lookup(name, args, now)
		}
	}
	if len(missing) == 4 {
		return "Refresh emote sources in the dashboard."
	}
	prefix := ""
	if len(missing) > 0 {
		prefix = "Partial (missing " + strings.Join(missing, ", ") + ") • "
	}
	return prefix + idx.describe(name, arg, now)
}
func (idx emoteIndex) describe(name, arg string, now time.Time) string {
	if name == "ecount" {
		return fmt.Sprintf("%d distinct channel codes", len(idx))
	}
	var codes []string
	for code := range idx {
		codes = append(codes, code)
	}
	slices.Sort(codes)
	switch name {
	case "emote", "emoteid", "emotelink":
		codes = []string{arg}
	case "emoteoftheday":
		if len(codes) > 0 {
			codes = []string{codes[now.UTC().YearDay()%len(codes)]}
		}
	}
	var results []string
	for _, code := range codes {
		if name == "emotesearch" && !strings.Contains(code, arg) {
			continue
		}
		var labels, providers []string
		for _, e := range idx[code] {
			if name == "animated" && !e.animated {
				continue
			}
			if !slices.Contains(providers, e.provider) {
				providers = append(providers, e.provider)
			}
			label := e.provider
			if name == "emoteid" {
				label += " " + e.id
			}
			if name == "emotelink" {
				label += " " + e.url
			}
			if !slices.Contains(labels, label) {
				labels = append(labels, label)
			}
		}
		if len(labels) == 0 || name == "emoteconflicts" && len(providers) < 2 {
			continue
		}
		results = append(results, code+" ("+strings.Join(labels, ", ")+")")
		if len(results) == 5 {
			break
		}
	}
	if len(results) == 0 {
		return "No matches in refreshed sets."
	}
	return strings.Join(results, " • ")
}

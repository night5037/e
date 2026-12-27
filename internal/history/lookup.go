package history

import (
	"fmt"
	"strings"
	"time"
	"unicode"
)

// Titles and category names are untrusted public strings. Keep a single line
// and prevent a remote title from inserting a mention in the preview.
func clean(s string, limit int) string {
	s = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) || unicode.Is(unicode.Cf, r) || r == '@' {
			return ' '
		}
		return r
	}, s)
	runes := []rune(strings.Join(strings.Fields(s), " "))
	if len(runes) > limit {
		return string(runes[:limit]) + "…"
	}
	return string(runes)
}
func (r stream) duration() time.Duration {
	if r.DurationSeconds != nil {
		return time.Duration(*r.DurationSeconds) * time.Second
	}
	if r.EndedAt != nil {
		return r.EndedAt.Sub(r.StartedAt)
	}
	return 0
}
func (r stream) label() string {
	return r.StartedAt.UTC().Format("2006-01-02 15:04") + " UTC · " + r.duration().Truncate(time.Second).String()
}
func (s snapshot) games() string {
	var labels []string
	prev := ""
	partial := false
	for _, part := range s.latest.Segments {
		label := clean(s.latest.Categories[part.CategoryID].Name, 40)
		if label == "" {
			partial = true
			continue
		}
		if label == prev {
			continue
		}
		if len(labels) == 6 {
			partial = true
			break
		}
		labels = append(labels, label)
		prev = label
	}
	if len(labels) == 0 {
		return "Latest category timeline unavailable."
	}
	if partial {
		labels = append(labels, "partial timeline")
	}
	return strings.Join(labels, " → ")
}

func (s snapshot) lastPlayed(name string) string {
	cutoff := s.fetched.Add(-30 * 24 * time.Hour)
	var latest time.Time
	for _, part := range s.latest.Segments {
		if part.To.After(latest) && !part.To.After(s.fetched.Add(time.Minute)) && strings.EqualFold(s.latest.Categories[part.CategoryID].Name, name) {
			latest = part.To
		}
	}
	if !latest.Before(cutoff) {
		return "Latest indexed category segment through " + latest.UTC().Format("2006-01-02 15:04 UTC") + " • partial 30d coverage"
	}
	for _, r := range s.Streams {
		if r.StartedAt.Before(cutoff) {
			break
		}
		if r.Category != nil && strings.EqualFold(name, r.Category.Name) {
			return "Latest matching main category • stream began " + r.StartedAt.UTC().Format("2006-01-02 15:04 UTC") + " • partial 30d coverage"
		}
	}
	return "No match in indexed main categories or latest timeline • partial 30d coverage."
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	key := home
	if name == "lastplayed" && len(args) == 2 {
		if !login.MatchString(args[1]) {
			return ErrChannel.Error()
		}
		key = strings.ToLower(args[1])
		args = args[:1]
	}
	if name != "lastplayed" && len(args) > 0 && args[0] != "" {
		if !login.MatchString(args[0]) {
			return ErrChannel.Error()
		}
		key = strings.ToLower(args[0])
	}
	s, ok := c.read(key, now)
	if !ok {
		return "Refresh stream history for " + key + " in the dashboard."
	}
	prefix := "Lurkology • " + key + " • "
	switch name {
	case "vod":
		if s.vodID == "" {
			return prefix + "No completed public archive found on the latest page."
		}
		return prefix + "https://www.twitch.tv/videos/" + s.vodID
	case "gamesplayed":
		return prefix + s.games()
	case "lastplayed":
		if len(args) != 1 || strings.TrimSpace(args[0]) == "" {
			return "Use -lastplayed <category>."
		}
		return prefix + s.lastPlayed(strings.TrimSpace(args[0]))
	case "downtime":
		if len(s.Streams) > 0 && s.Streams[0].EndedAt == nil {
			return prefix + "Broadcast in progress at " + s.fetched.Format("2006-01-02 15:04 UTC")
		}
	case "laststream", "streamhistory":
	case "calendar":
		month := now.Format("2006-01")
		if len(args) > 1 && args[1] != "" {
			month = args[1]
		}
		return prefix + s.calendar(month, now.Location())
	case "titles":
		return prefix + s.titles()
	case "coverage":
		if len(s.Streams) == 0 {
			return prefix + "No indexed streams. Coverage unknown."
		}
		gap := "No further page reported"
		if s.NextOffset != nil || len(s.Streams) >= 100 {
			gap = "Partial index, older streams may be missing"
		}
		return prefix + fmt.Sprintf("%d indexed starts • %s to %s UTC • %s • Gaps do not establish downtime.", len(s.Streams), s.Streams[len(s.Streams)-1].StartedAt.UTC().Format(time.DateOnly), s.Streams[0].StartedAt.UTC().Format(time.DateOnly), gap)
	case "records":
		return prefix + s.records(args, now)
	case "comparison":
		if key == home {
			return "Choose a second channel."
		}
		base, ok := c.read(home, now)
		if !ok {
			return "Refresh stream history for " + home + " first."
		}
		return comparison(base, s, key, args, now)
	default:
		return "Unknown history lookup."
	}
	var lines []string
	for _, r := range s.Streams {
		if r.EndedAt == nil {
			continue
		}
		switch name {
		case "downtime":
			return prefix + max(time.Duration(0), now.Sub(*r.EndedAt)).Truncate(time.Second).String() + " since last indexed end • checked " + s.fetched.Format("2006-01-02 15:04 UTC")
		case "laststream":
			text := prefix + r.label()
			if r.Category != nil && r.Category.Name != "" {
				text += " • " + clean(r.Category.Name, 56)
			}
			if r.Title != "" {
				text += " • " + clean(r.Title, 150)
			}
			return text
		default:
			lines = append(lines, r.label())
		}
		if len(lines) == 3 {
			break
		}
	}
	if len(lines) == 0 {
		return prefix + "No completed streams indexed on this page."
	}
	return prefix + strings.Join(lines, " • ")
}

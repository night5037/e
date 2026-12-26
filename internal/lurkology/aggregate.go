// Package lurkology keeps only formatted public channel aggregates in memory.
// Unknown JSON fields (including chatter lists) are never materialized.
package lurkology

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

const Channel = "yourragegaming"
const MaxAge = 15 * time.Minute

func Supported(period string) bool {
	switch period {
	case "7d", "30d", "90d", "1y", "all":
		return true
	}
	return false
}

type stat struct{ Value *float64 }
type stats struct {
	Period struct {
		Name     string
		From, To time.Time
		Days     int
	}
	AvgViewers, PeakViewers, HoursStreamed, ChatMessages, UniqueChatters stat
	Days                                                                 []struct {
		Day                    time.Time
		ChatMessages, Chatters *int64
	}
}
type streams struct {
	Streams []struct {
		ID        string
		StartedAt time.Time
		EndedAt   *time.Time
	}
	NextOffset *int
}
type activity struct {
	Emotes []struct {
		Name     string
		Provider string
		Uses     int64
	}
	PerMinute []struct {
		T time.Time
		V *int64
	}
}

type Snapshot struct {
	Fetched time.Time
	Answers map[string]string
}

func (s Snapshot) Reply(name string, now time.Time) string {
	if s.Fetched.IsZero() || now.Before(s.Fetched) || now.Sub(s.Fetched) > MaxAge {
		return ""
	}
	return s.Answers[name]
}

func number(v *float64, unit string) string {
	if v == nil || *v < 0 || *v > 1e16 {
		return "unavailable"
	}
	return strconv.FormatFloat(*v, 'f', -1, 64) + " " + unit
}

func (s stats) summary(period string, now time.Time, history streams) map[string]string {
	p := s.Period
	if p.Name != period || p.From.IsZero() || !p.From.Before(p.To) || p.To.After(now.Add(time.Minute)) || now.Sub(p.To) > MaxAge || p.Days <= 0 {
		return nil
	}
	prefix := fmt.Sprintf("Lurkology • %s • %s to %s UTC • ", period, p.From.UTC().Format(time.DateOnly), p.To.UTC().Format("2006-01-02 15:04"))
	seen := map[string]bool{}
	messages, chatters := 0, 0
	for _, d := range s.Days {
		key := d.Day.UTC().Format(time.DateOnly)
		if d.Day.Before(p.From) || d.Day.After(p.To) || seen[key] {
			continue
		}
		seen[key] = true
		if d.ChatMessages != nil && *d.ChatMessages >= 0 {
			messages++
		}
		if d.Chatters != nil && *d.Chatters >= 0 {
			chatters++
		}
	}
	metric := func(value *float64, unit string, covered int) string {
		if covered == 0 {
			return prefix + unit + " unavailable (no daily coverage)"
		}
		result := number(value, unit)
		if result == "unavailable" {
			result = unit + " unavailable"
		}
		if covered < p.Days {
			result += fmt.Sprintf(" • partial coverage %d/%d UTC days", covered, p.Days)
		}
		return prefix + result
	}
	return map[string]string{
		"peak":           metric(s.PeakViewers.Value, "peak viewers", len(seen)),
		"avgviewers":     metric(s.AvgViewers.Value, "average viewers", len(seen)),
		"hourslive":      metric(s.HoursStreamed.Value, "hours live", len(seen)),
		"chatvolume":     metric(s.ChatMessages.Value, "messages", messages),
		"uniquechatters": metric(s.UniqueChatters.Value, "distinct chatters", chatters),
		"streamcount":    prefix + history.completed(p.From, p.To),
	}
}

// The stats stream total may include an ongoing broadcast. Count only finished
// broadcasts started in the window. Never extrapolate past the first page.
func (h streams) completed(from, to time.Time) string {
	if h.Streams == nil {
		return "completed stream count unavailable"
	}
	complete := h.NextOffset == nil && len(h.Streams) < 100
	seen := map[string]bool{}
	count := 0
	for _, r := range h.Streams {
		if r.ID == "" || r.StartedAt.IsZero() || seen[r.ID] {
			return "completed stream count unavailable"
		}
		seen[r.ID] = true
		if r.StartedAt.Before(from) {
			complete = true
			continue
		}
		if r.EndedAt == nil || r.EndedAt.After(to) || r.StartedAt.After(to) {
			continue
		}
		if r.EndedAt.Before(r.StartedAt) {
			return "completed stream count unavailable"
		}
		count++
	}
	if !complete {
		return fmt.Sprintf("at least %d completed streams • partial page", count)
	}
	return fmt.Sprintf("%d completed streams", count)
}

func (a activity) latest(now time.Time) string {
	var latest time.Time
	var value int64
	for _, p := range a.PerMinute {
		if p.V != nil && *p.V >= 0 && p.T.After(latest) && !p.T.After(now.Add(time.Minute)) {
			latest = p.T
			value = *p.V
		}
	}
	if latest.IsZero() {
		return ""
	}
	return fmt.Sprintf("Lurkology • latest indexed minute %s UTC • %d messages/min", latest.UTC().Format("2006-01-02 15:04"), value)
}

func Query(name string, args []string) (string, string) {
	arg := ""
	if len(args) > 0 {
		arg = strings.ToLower(args[0])
	}
	if name == "chatactivity" {
		if arg != "" && arg != Channel {
			return "", "Lurkology is configured for yourragegaming only."
		}
		return "minute", ""
	}
	if arg == "" {
		arg = "7d"
	}
	if !Supported(arg) {
		return "", "Use 7d, 30d, 90d, 1y or all. Lurkology stats do not support 24h."
	}
	return arg, ""
}

// Preserve provider ranking and capitalization. Only format the top five.
func (a activity) top(period string, now time.Time) string {
	var entries []string
	for _, e := range a.Emotes {
		if len(e.Name) > 64 || e.Name == "" || e.Uses <= 0 || strings.ContainsAny(e.Name, "@<>| \r\n\t") {
			continue
		}
		switch e.Provider {
		case "twitch", "7tv", "bttv", "ffz", "kick":
		default:
			continue
		}
		entries = append(entries, fmt.Sprintf("%s (%s) %d", e.Name, e.Provider, e.Uses))
		if len(entries) == 5 {
			break
		}
	}
	if len(entries) == 0 {
		return "No ranked emotes reported for " + period + "."
	}
	return "Lurkology • " + period + " • checked " + now.UTC().Format("2006-01-02 15:04 UTC") + " • " + strings.Join(entries, " • ")
}

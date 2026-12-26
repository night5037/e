package preview

import (
	"context"
	"github.com/night5037/e/internal/command"
	"time"
)

type Source interface {
	Refresh(context.Context, string) (time.Time, error)
}

// SourceForRefresh is called under the app lock. Only the thread-safe
// provider is retained while the lock is released for the network call.
func (s *Session) SourceForRefresh(name string) Source {
	trigger, provider := s.source(name)
	spec, ok := command.Lookup(trigger)
	if !ok || !s.data.Controls.available(spec) {
		return nil
	}
	return provider
}

func (s *Session) source(source string) (string, Source) {
	switch source {
	case "translation":
		return "translate", s.translator
	case "words":
		return "define", s.words
	case "tv":
		return "show", s.screen.TV()
	case "movie":
		return "movie", s.screen.Movies()
	case "anime":
		return "anime", s.anime
	case "gameinfo":
		return "gameinfo", s.games
	case "weather":
		return "weather", s.conditions
	case "nba":
		return "nba", s.basketball
	case "ffz":
		return "ffz", s.franker
	case "bttv":
		return "bttv", s.better
	case "seventv":
		return "set", s.seven
	case "history":
		return "streamhistory", s.history
	case "potat":
		return "emote", s.potat
	case "jaylen":
		return "events", s.events
	default:
		return "", nil
	}
}

// HistoryView reads only explicitly refreshed history. No additional provider calls.
func (s *Session) HistoryView(view, key, period, user, zone string, now time.Time) string {
	if s.SourceForRefresh("history") == nil || !validUser(user) {
		return "History unavailable."
	}
	switch view {
	case "comparison", "titles", "records", "coverage":
	case "calendar":
		if len(zone) > 80 || zone == "Local" {
			return "Invalid time zone."
		}
		loc, err := time.LoadLocation(zone)
		if err != nil {
			return "Invalid time zone."
		}
		now = s.data.People[user].local(now.In(loc))
	default:
		return "Unknown history view."
	}
	return s.history.Lookup(view, []string{key, period}, now)
}

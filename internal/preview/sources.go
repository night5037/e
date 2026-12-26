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

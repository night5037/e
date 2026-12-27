package preview

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/gameinfo"
	"github.com/night5037/e/internal/lurkology"
	"github.com/night5037/e/internal/nba"
	"github.com/night5037/e/internal/screen"
	"strings"
	"sync"
	"time"
)

const LookupNames = "weather forecast rain sunset movie cast director show episode nextair anime manga airing studio gameinfo platforms release developer steamplayers pokemon define synonyms antonyms nba downtime laststream vod streamhistory gamesplayed lastplayed peak hourslive avgviewers streamcount chatactivity uniquechatters chatvolume topemotes events recentevents eventsearch eventday coverage subevents raids announcements giftvolume set seventv bttv ffz recentlyadded removedemotes emote emotes ecount emotesearch emoteid emotelink animated emoteconflicts emoteoftheday globalemotes"

// NewPublicLookup owns only in-memory provider caches. No desktop dispatch,
// named profiles, credentials, operator controls or disk access.
func NewPublicLookup(defaultLogin ...string) command.Handler {
	s, _ := OpenSession("")
	return func(ctx context.Context, r command.Request) (string, error) {
		if ctx.Err() != nil {
			return "", ctx.Err()
		}
		if r.Command.Access != "Anyone" || r.Command.Mode != "Both" || !strings.Contains(" "+LookupNames+" ", " "+r.Command.Name+" ") {
			return "", command.ErrDisabled
		}
		ctx, cancel := context.WithTimeout(ctx, 6*time.Second)
		defer cancel()
		args := r.Args
		switch r.Command.Name {
		case "lastplayed":
			login := Channel
			if len(defaultLogin) > 0 {
				login = defaultLogin[0]
			}
			terms := strings.Fields(strings.Join(args, " "))
			if len(terms) > 0 && strings.HasPrefix(terms[0], "@") {
				login = strings.TrimPrefix(terms[0], "@")
				terms = terms[1:]
			} else if len(terms) > 0 && strings.HasPrefix(terms[len(terms)-1], "@") {
				login = strings.TrimPrefix(terms[len(terms)-1], "@")
				terms = terms[:len(terms)-1]
			}
			if len(terms) == 0 || login == "" {
				return "Use ?lastplayed <category> [@channel].", nil
			}
			args = []string{strings.Join(terms, " "), login}
		case "downtime", "laststream", "vod", "streamhistory", "gamesplayed":
			if len(args) == 0 && len(defaultLogin) > 0 {
				args = []string{defaultLogin[0]}
			}
		}
		out := s.publicLookup(ctx, r.Command.Name, args)
		if out == "" || strings.Contains(strings.ToLower(out), "dashboard") {
			return "No fresh data for -" + r.Command.Name + ". Check ?help " + r.Command.Name + " or try again later.", nil
		}
		return out, nil
	}
}

func (s *Session) publicLookup(ctx context.Context, name string, args []string) string {
	key := strings.Join(args, " ")
	first, last := "", ""
	if len(args) > 0 {
		first = args[0]
		last = args[len(args)-1]
	}
	var src string
	var lookup func(string, []string, time.Time) string
	switch name {
	case "weather", "forecast", "rain", "sunset":
		src, lookup = "weather", s.conditions.Lookup
	case "movie", "director", "cast":
		if !s.screen.MovieConfigured() {
			return "Movie lookups need an OMDb key from the bot operator."
		}
		src, lookup = "movie", s.screen.Lookup
	case "show", "episode", "nextair":
		src, lookup = "tv", s.screen.Lookup
	case "anime", "airing", "studio", "manga":
		src, lookup = "anime", s.anime.Lookup
		if name == "manga" {
			key = "manga:" + key
		}
	case "gameinfo", "platforms", "release", "developer", "steamplayers", "pokemon":
		src, lookup, key = "gameinfo", s.games.Lookup, gameinfo.RefreshKey(name, first)
	case "define", "synonyms", "antonyms":
		src, lookup = "words", s.words.Lookup
	case "nba":
		var err error
		key, args, err = nba.Query(args, time.Now())
		if err != nil {
			return "Try ?nba Knicks, ?nba tomorrow or ?nba NY 12-25-2026."
		}
		src, lookup = "nba", s.basketball.Lookup
	case "downtime", "laststream", "vod", "streamhistory", "gamesplayed", "lastplayed":
		src, lookup, key = "history", s.history.Lookup, Channel
		if name == "lastplayed" && len(args) == 2 {
			key = last
		} else if name != "lastplayed" && first != "" {
			key = strings.TrimPrefix(first, "@")
			args = []string{key}
		}
	case "peak", "hourslive", "avgviewers", "streamcount", "chatactivity", "uniquechatters", "chatvolume", "topemotes":
		period, problem := lurkology.Query(name, args)
		if problem != "" {
			return problem
		}
		if period == "minute" {
			period = "7d"
		}
		_, _ = s.RefreshAnalytics(ctx, period)
		return s.analytics.Lookup(name, args, time.Now())
	case "events", "recentevents", "eventsearch", "eventday", "coverage", "subevents", "raids", "announcements", "giftvolume":
		src, lookup, key = "jaylen", s.events.Lookup, ""
		if len(last) == 4 || name == "eventday" {
			key = last
		}
	case "set", "seventv", "recentlyadded", "removedemotes":
		src, lookup, key = "seventv", s.seven.Lookup, Channel
	case "bttv":
		src, lookup, key = "bttv", s.better.Lookup, Channel
	case "ffz":
		src, lookup, key = "ffz", s.franker.Lookup, Channel
	case "globalemotes":
		src, lookup, key = strings.ToLower(first), s.catalogEmotes, "global"
		if src == "7tv" || src == "seventv" {
			src = "seventv"
			key = Channel
		} else if src != "ffz" && src != "bttv" {
			return "Choose 7tv, bttv or ffz."
		}
	case "emote", "emotes", "ecount", "emotesearch", "emoteid", "emotelink", "animated", "emoteconflicts", "emoteoftheday":
		var wg sync.WaitGroup
		for _, source := range []Source{s.seven, s.better, s.franker} {
			wg.Go(func() { _, _ = source.Refresh(ctx, Channel) })
		}
		wg.Wait()
		if (name == "emote" || name == "emoteid" || name == "emotelink") && first != "" {
			_, _ = s.potat.Refresh(ctx, first)
		}
		return s.catalogEmotes(name, args, time.Now())
	default:
		return ""
	}
	_, provider := s.source(src)
	if provider == nil {
		return ""
	}
	if _, err := provider.Refresh(ctx, key); err != nil && src == "movie" {
		return screen.MovieFailure(err)
	}
	return lookup(name, args, time.Now())
}

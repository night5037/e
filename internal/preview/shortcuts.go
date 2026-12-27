package preview

import (
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"unicode"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/api"
)

const (
	shortcutLimit    = 20
	shortcutPageSize = 5
)

// Values contain one canonical command with optional literal arguments.
// The session owns persistence, profile selection and authorization.
type shortcutState map[string]map[string]string

var shortcutName = regexp.MustCompile("^[a-zA-Z0-9]{1,64}$")

func (s *shortcutState) export(user string) any { return maps.Clone((*s)[user]) }

func (s *shortcutState) forget(user string) {
	delete(*s, user)
}

// Never infer that a handler is read-only from its category or permission.
// Both shortcuts and chains use the same allowlist and syntax checks.
func readOnlyCommand(line string) (command.Request, bool) {
	if strings.Contains(line, "|") {
		return command.Request{}, false
	}
	r, err := command.Parse(command.Input{Text: line})
	if err != nil || r.Command.Stage != api.Preview || r.Command.Access == api.Owner {
		return command.Request{}, false
	}
	switch r.Command.Name {
	case "ping", "commands", "status", "reminders", "nextreminder", "privacy",
		"profile", "joindate", "cookies", "cookiestats", "gifters", "cookiejar",
		"channel", "schedule", "channelid", "vods", "streaminfo", "uptime", "title", "game", "viewers", "tags", "streamlanguage", "chatmode", "slowmode", "followmode", "channelage", "events", "recentevents", "subevents", "announcements", "giftvolume", "emote", "emoteid", "emotelink", "eventsearch", "eventday", "coverage", "raids", "downtime", "laststream", "vod", "streamhistory", "gamesplayed", "lastplayed", "topemotes", "linecount", "topchatters", "offlinerscore", "offliners", "streak", "activity", "wrapped", "myrank", "commandstats", "set", "seventv", "recentlyadded", "removedemotes", "bttv", "ffz", "twitchemotes", "emotes", "ecount", "emotesearch", "animated", "emoteconflicts", "emoteoftheday", "globalemotes", "topartists", "compat", "topcompat", "song", "scrobbles", "plays", "trackplays", "whoknows", "toptracks", "topalbums", "recenttracks", "weekplays", "similarartists", "artisttags", "nba", "weather", "forecast", "rain", "sunset", "time", "timeconvert", "until", "weekday", "gameinfo", "platforms", "release", "developer", "steamplayers", "pokemon", "anime", "manga", "airing", "studio", "show", "episode", "nextair", "movie", "cast", "director", "define", "synonyms", "antonyms", "translate", "convert", "calculate", "peak", "hourslive", "avgviewers", "streamcount", "chatactivity", "uniquechatters", "chatvolume":
		return r, true
	}
	return command.Request{}, false
}

func (s *shortcutState) command(user, name string, args []string) string {
	if !communityUser(user) {
		return "Choose a preview profile."
	}
	mine := (*s)[user]
	if name == "aliases" {
		page := 1
		if len(args) > 1 {
			return "Usage: ?aliases [page]"
		}
		if len(args) == 1 {
			n, err := strconv.Atoi(args[0])
			if err != nil || n < 1 {
				return "Usage: ?aliases [page]"
			}
			page = n
		}
		if len(mine) == 0 {
			return "No saved shortcuts."
		}
		pages := (len(mine) + shortcutPageSize - 1) / shortcutPageSize
		if page > pages {
			return fmt.Sprintf("Choose a page from 1 to %d.", pages)
		}
		keys := make([]string, 0, len(mine))
		for k := range mine {
			keys = append(keys, Prefix+k)
		}
		slices.Sort(keys)
		start := (page - 1) * shortcutPageSize
		return fmt.Sprintf("Shortcuts %d/%d • %s", page, pages, strings.Join(keys[start:min(start+shortcutPageSize, len(keys))], " "))
	}
	if len(args) == 0 || !shortcutName.MatchString(args[0]) {
		return "Choose a shortcut name with 1–64 letters or digits."
	}
	key := strings.ToLower(args[0])
	if name == "unalias" && len(args) == 1 {
		if _, exists := mine[key]; !exists {
			return "No matching shortcut."
		}
		delete(mine, key)
		if len(mine) == 0 {
			s.forget(user)
		}
		return "Shortcut removed."
	}
	if name != "alias" || len(args) < 2 || len(args) > 3 {
		return "Usage: ?alias <shortcut> <command> [args]"
	}
	if _, exists := command.Lookup(key); exists || key == "rem" {
		return "That name is reserved."
	}
	if _, exists := mine[key]; !exists && len(mine) >= shortcutLimit {
		return "Shortcut limit reached. Remove one with ?unalias."
	}
	target := Prefix + strings.TrimPrefix(args[1], Prefix)
	suffix := ""
	if len(args) == 3 {
		suffix = " " + args[2]
	}
	req, ok := readOnlyCommand(target + suffix)
	if !ok {
		return "Choose a single read-only command with valid arguments."
	}
	if *s == nil {
		*s = make(shortcutState)
	}
	if mine == nil {
		mine = make(map[string]string)
		(*s)[user] = mine
	}
	mine[key] = Prefix + req.Command.Name + suffix
	return "Shortcut saved. Try " + Prefix + key + "."
}

// Revalidate stored targets on each use, including after catalog changes.
// Built-ins and their aliases always win, even if the feature is disabled.
func (s *shortcutState) expand(user, line string) (string, bool) {
	if !communityUser(user) || len(line) > 2048 || !strings.HasPrefix(line, Prefix) {
		return line, false
	}
	raw := strings.TrimPrefix(line, Prefix)
	name := raw
	if i := strings.IndexFunc(raw, unicode.IsSpace); i >= 0 {
		name = raw[:i]
	}
	if !shortcutName.MatchString(name) {
		return line, false
	}
	key := strings.ToLower(name)
	if _, reserved := command.LiveLookup(key); reserved || key == "rem" {
		return line, false
	}
	saved, ok := (*s)[user][key]
	if !ok {
		return line, false
	}
	expanded := saved + raw[len(name):]
	if _, ok := readOnlyCommand(expanded); !ok {
		return line, false
	}
	return expanded, true
}

// Validate every member before the caller dispatches any of them. A chain
// neither feeds output to later commands nor invokes stored user text.
func splitChain(line string) ([]string, bool) {
	if !strings.HasPrefix(line, Prefix) || !strings.Contains(line, "|") {
		return nil, false
	}
	if len(line) > 2048 || strings.Count(line, "|") > 2 || strings.ContainsAny(line, "\u2028\u2029") || strings.IndexFunc(line, func(c rune) bool { return c != '\t' && unicode.IsControl(c) }) >= 0 {
		return nil, true
	}
	parts := strings.Split(line, "|")
	for i, text := range parts {
		parts[i] = strings.TrimSpace(text)
		if _, ok := readOnlyCommand(parts[i]); !ok {
			return nil, true
		}
	}
	return parts, true
}

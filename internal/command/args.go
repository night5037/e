package command

import (
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var (
	argLogin    = regexp.MustCompile(`^[A-Za-z0-9_]{1,25}$`)
	argFeature  = regexp.MustCompile(`^[A-Za-z][A-Za-z0-9_-]{0,63}$`)
	argEpisode  = regexp.MustCompile(`(?i)^s[0-9]{2}e[0-9]{2}$`)
	argDateLike = regexp.MustCompile(`^[0-9]{4}-[0-9]+-[0-9]+$`)
	argWeekLike = regexp.MustCompile(`^[+-]?[0-9]+$`)
	argYear     = regexp.MustCompile(`^[0-9]{4}$`)
	argDuration = regexp.MustCompile(`^([1-9][0-9]*[smhdw])+$`)
)

func positiveArg(s string) bool {
	n, err := strconv.ParseInt(s, 10, 64)
	return err == nil && n > 0 && s[0] != '+'
}

func validDelay(s string) bool {
	if !argDuration.MatchString(s) {
		return false
	}
	remaining := int64((1<<63 - 1) / time.Second)
	for len(s) > 0 {
		i := strings.IndexAny(s, "smhdw")
		n, err := strconv.ParseInt(s[:i], 10, 64)
		unit := map[byte]int64{'s': 1, 'm': 60, 'h': 3600, 'd': 86400, 'w': 604800}[s[i]]
		if err != nil || n > remaining/unit {
			return false
		}
		remaining -= n * unit
		s = s[i+1:]
	}
	return true
}

func validArg(kind, s string) bool {
	if strings.TrimSpace(s) == "" {
		return false
	}
	switch kind {
	case "id", "page", "count", "appid", "week", "minutes", "length", "column", "option":
		return positiveArg(s)
	case "duration", "interval":
		return validDelay(s)
	case "@user":
		return strings.HasPrefix(s, "@") && argLogin.MatchString(s[1:])
	case "channel", "login":
		return argLogin.MatchString(s)
	case "year", "season":
		return argYear.MatchString(s)
	case "shortcut":
		return len(s) <= 64 && normalize(s) != "" && !strings.EqualFold(s, "rem")
	case "feature":
		return argFeature.MatchString(s)
	case "command":
		return normalize(strings.TrimPrefix(s, Prefix)) != ""
	case "note", "reason":
		return utf8.RuneCountInString(s) <= 400
	case "SxxExx":
		return argEpisode.MatchString(s)
	case "date":
		_, err := time.Parse("2006-01-02", s)
		return err == nil
	case "time":
		_, err := time.Parse("15:04", s)
		return len(s) == 5 && err == nil
	case "MM-DD":
		_, err := time.Parse("01-02", s)
		return err == nil
	case "on/off":
		return s == "on" || s == "off"
	case "choices separated by commas":
		choices := strings.Split(s, ",")
		for _, c := range choices {
			if strings.TrimSpace(c) == "" {
				return false
			}
		}
		return len(choices) >= 2
	case "code", "word", "period", "key", "type", "letter", "zone", "language", "format", "provider":
		return strings.IndexFunc(s, unicode.IsSpace) < 0
	}
	return true
}

type argToken struct {
	value, gap string
	quoted     bool
}

// Only double quotes at a word boundary start a group. Neither escapes nor
// substitutions are evaluated. Keep original separators for rest arguments.
func argTokens(s string) ([]argToken, bool) {
	var out []argToken
	for len(s) > 0 {
		word := strings.TrimLeftFunc(s, unicode.IsSpace)
		if word == "" {
			break
		}
		t := argToken{gap: s[:len(s)-len(word)]}
		if word[0] == '"' {
			end := strings.IndexByte(word[1:], '"')
			if end < 0 {
				return nil, false
			}
			t.quoted = true
			t.value = word[1 : end+1]
			s = word[end+2:]
			if r, _ := utf8.DecodeRuneInString(s); s != "" && !unicode.IsSpace(r) {
				return nil, false
			}
		} else {
			end := strings.IndexFunc(word, unicode.IsSpace)
			if end < 0 {
				end = len(word)
			}
			t.value, s = word[:end], word[end:]
		}
		if strings.TrimSpace(t.value) == "" {
			return nil, false
		}
		out = append(out, t)
	}
	return out, true
}

func joinArgs(tokens []argToken) string {
	var b strings.Builder
	for i, t := range tokens {
		if i > 0 {
			b.WriteString(t.gap)
		}
		b.WriteString(t.value)
	}
	return b.String()
}

func restArg(kind string) bool {
	switch kind {
	case "reason", "note", "args", "text", "title", "achievement", "idea", "category", "artist", "player", "team", "city", "series", "anime", "name", "expression", "topic", "term", "dog", "phrase", "words", "guess", "claim", "YRG question", "choices separated by commas":
		return true
	}
	return false
}

// parseArgs accepts catalog syntax. Optional fields are omitted, and the
// track separator is syntax only. Provider-specific checks belong to handlers.
func parseArgs(name, pattern, tail string) ([]string, bool) {
	if !utf8.ValidString(tail) || strings.ContainsAny(tail, "\r\n\x00") {
		return nil, false
	}
	tokens, ok := argTokens(tail)
	if !ok {
		return nil, false
	}
	if len(tokens) == 0 {
		return nil, !strings.Contains(pattern, "<")
	}
	if pattern == "" {
		return nil, false
	}
	last := tokens[len(tokens)-1]
	var suffix []string
	switch pattern {
	case "<artist> [@user]", "<artist> / <track> [@user]", "[period] [@user]":
		if !last.quoted && strings.HasPrefix(last.value, "@") {
			if !validArg("@user", last.value) {
				return nil, false
			}
			suffix = []string{last.value}
			tokens = tokens[:len(tokens)-1]
		}
		if pattern == "[period] [@user]" {
			if len(tokens) == 0 {
				return suffix, true
			}
			if len(tokens) != 1 || !validArg("period", tokens[0].value) {
				return nil, false
			}
			return append([]string{tokens[0].value}, suffix...), true
		}
		if len(tokens) == 0 {
			return nil, false
		}
		for _, t := range tokens {
			if !t.quoted && strings.HasPrefix(t.value, "@") {
				return nil, false
			}
		}
		if name == "trackplays" || strings.Contains(pattern, " / ") {
			sep := -1
			for i, t := range tokens {
				if t.value == "/" && !t.quoted {
					if sep >= 0 {
						return nil, false
					}
					sep = i
				}
			}
			if sep <= 0 || sep >= len(tokens)-1 {
				return nil, false
			}
			return append([]string{joinArgs(tokens[:sep]), joinArgs(tokens[sep+1:])}, suffix...), true
		}
		return append([]string{joinArgs(tokens)}, suffix...), true
	case "<series> <SxxExx>":
		if len(tokens) < 2 || !validArg("SxxExx", last.value) {
			return nil, false
		}
		return []string{joinArgs(tokens[:len(tokens)-1]), last.value}, true
	case "<film> [year]", "<title> [year]", "<title> [platform]", "[team] [date]", "[club] [date]", "[school] [date]", "[team] [week]", "[school] [week]":
		kind := strings.TrimSuffix(strings.Split(pattern, " [")[1], "]")
		hasSuffix := validArg(kind, last.value)
		if !last.quoted && !hasSuffix && ((kind == "date" && argDateLike.MatchString(last.value)) || (kind == "week" && argWeekLike.MatchString(last.value))) {
			return nil, false
		}
		if kind == "platform" {
			switch strings.ToLower(last.value) {
			case "pc", "mac", "linux", "xbox", "ps4", "ps5", "switch", "ios", "android", "xboxone", "ps3", "windows":
				hasSuffix = true
			default:
				hasSuffix = last.quoted || tokens[0].quoted
			}
		}
		if len(tokens) == 1 && pattern[0] == '[' && hasSuffix {
			return []string{last.value}, true
		}
		if len(tokens) > 1 && hasSuffix && (!last.quoted || kind == "platform") {
			return []string{joinArgs(tokens[:len(tokens)-1]), last.value}, true
		}
		return []string{joinArgs(tokens)}, true
	case "<YRG question>", "<choices separated by commas>", "<question>":
		v := joinArgs(tokens)
		if !validArg(strings.Trim(pattern, "<>"), v) {
			return nil, false
		}
		return []string{v}, true
	}
	var args []string
	fields := strings.Fields(pattern)
	for i, field := range fields {
		kind := strings.Trim(field, "<>[]")
		optional := field[0] == '['
		if len(tokens) == 0 {
			if optional {
				continue
			}
			return nil, false
		}
		value := tokens[0].value
		if optional && kind == "@user" && !strings.HasPrefix(value, "@") {
			continue
		}
		if optional && kind == "channel" && len(tokens) == 1 && argYear.MatchString(value) {
			continue
		}
		if i == len(fields)-1 && restArg(kind) {
			value = joinArgs(tokens)
			tokens = nil
		} else {
			tokens = tokens[1:]
		}
		if !validArg(kind, value) {
			return nil, false
		}
		args = append(args, value)
	}
	if len(tokens) > 0 {
		return nil, false
	}
	return args, true
}

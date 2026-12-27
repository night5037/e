// Package phrasing edits only the text supplied with a command. It has no
// conversation history or external dependencies.
package phrasing

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"
)

const limit = 240

var replacements = map[string]string{
	"at this point in time": "now", "at the present time": "now",
	"due to the fact that": "because", "for the reason that": "because",
	"in the event that": "if", "in order to": "to",
	"in spite of the fact that": "although", "on a daily basis": "daily",
	"prior to": "before", "subsequent to": "after", "with regard to": "about",
	"make use of": "use", "utilize": "use", "utilized": "used", "utilizing": "using",
	"approximately": "about", "numerous": "many", "commence": "start",
	"commenced": "started", "at a later time": "later",
}

var phrases = func() *regexp.Regexp {
	var keys []string
	for k := range replacements {
		keys = append(keys, regexp.QuoteMeta(k))
	}
	re := regexp.MustCompile("(?i)(" + strings.Join(keys, "|") + ")")
	re.Longest()
	return re
}()

func word(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.IsMark(r) || r == '_'
}

// Rewrite simplifies familiar phrases without changing the case of unrelated
// words, including emote names. An empty result means no short edit was found.
func Rewrite(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	var out strings.Builder
	start := 0
	for _, span := range phrases.FindAllStringIndex(text, -1) {
		i, j := span[0], span[1]
		prev, _ := utf8.DecodeLastRuneInString(text[:i])
		next, _ := utf8.DecodeRuneInString(text[j:])
		if word(prev) || word(next) {
			continue
		}
		old := text[i:j]
		replacement, ok := replacements[strings.ToLower(old)]
		if !ok {
			continue
		}
		if old == strings.ToUpper(old) {
			replacement = strings.ToUpper(replacement)
		} else if old[0] >= 'A' && old[0] <= 'Z' {
			replacement = strings.ToUpper(replacement[:1]) + replacement[1:]
		}
		out.WriteString(text[start:i])
		out.WriteString(replacement)
		start = j
	}
	if start == 0 {
		return ""
	}
	out.WriteString(text[start:])
	if utf8.RuneCountInString(out.String()) > limit {
		return ""
	}
	return out.String()
}

var boundary = regexp.MustCompile(`[.!?]+["'”’)]*(\s+|$)|\n+`)

// Summary keeps the opening sentence for context. For longer passages it
// adds the sentence sharing the most distinct content words with other lines.
func Summary(text string) string {
	text = strings.TrimSpace(text)
	var lines []string
	start := 0
	for _, span := range boundary.FindAllStringIndex(text, -1) {
		line := strings.TrimSpace(text[start:span[1]])
		fields := strings.Fields(line)
		if len(fields) > 0 {
			switch strings.ToLower(fields[len(fields)-1]) {
			case "mr.", "mrs.", "ms.", "dr.", "prof.", "e.g.", "i.e.", "vs.", "a.m.", "p.m.":
				continue
			}
			lines = append(lines, line)
		}
		start = span[1]
	}
	if tail := strings.TrimSpace(text[start:]); tail != "" {
		lines = append(lines, tail)
	}
	if len(lines) < 2 || utf8.RuneCountInString(lines[0]) > limit {
		return ""
	}
	lead := lines[0]
	if len(lines) == 2 {
		return lead
	}
	counts := map[string]int{}
	sets := make([]map[string]bool, len(lines))
	for i, line := range lines {
		sets[i] = map[string]bool{}
		for _, w := range strings.FieldsFunc(strings.ToLower(line), func(r rune) bool { return !word(r) }) {
			if utf8.RuneCountInString(w) < 3 || sets[i][w] || strings.Contains(" the and was were are with that this for from has have had but not you they their ", " "+w+" ") {
				continue
			}
			sets[i][w] = true
			counts[w]++
		}
	}
	best, extra := 0, ""
	for i := 1; i < len(lines); i++ {
		if strings.EqualFold(lines[i], lead) || utf8.RuneCountInString(lead+" "+lines[i]) > limit {
			continue
		}
		score := 0
		for w := range sets[i] {
			if counts[w] > 1 {
				score++
			}
		}
		if score > best {
			best, extra = score, " "+lines[i]
		}
	}
	return lead + extra
}

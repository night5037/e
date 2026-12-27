package member

import (
	"slices"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

type picks struct {
	Artists []string
	Shared  bool
}
type overlap struct {
	Login  string
	Common []string
}
type report struct {
	picks
	Matches []overlap
}

func changeMusic(p *profile, c change, _ time.Time) bool {
	prefs, _ := p.data["music"].(picks)
	switch c.Action {
	case "music.set":
		prefs = picks{}
		for _, part := range strings.Split(c.Value, ",") {
			artist := strings.TrimSpace(part)
			if artist == "" || utf8.RuneCountInString(artist) > 40 || strings.IndexFunc(artist, unicode.IsControl) >= 0 || len(prefs.Artists) >= 8 {
				return false
			}
			if !slices.ContainsFunc(prefs.Artists, func(a string) bool { return strings.EqualFold(a, artist) }) {
				prefs.Artists = append(prefs.Artists, artist)
			}
		}
	case "music.share":
		if len(prefs.Artists) == 0 {
			return false
		}
		prefs.Shared = true
	case "music.hide":
		prefs.Shared = false
	case "music.clear":
		prefs = picks{}
	default:
		return false
	}
	p.data["music"] = prefs
	return true
}
func compare(p *profile, members map[string]*profile, _ time.Time) any {
	mine, _ := p.data["music"].(picks)
	out := report{picks: mine}
	if !mine.Shared {
		return out
	}
	for _, q := range members {
		other, _ := q.data["music"].(picks)
		if q == p || !other.Shared {
			continue
		}
		m := overlap{Login: q.login}
		for _, a := range mine.Artists {
			if slices.ContainsFunc(other.Artists, func(b string) bool { return strings.EqualFold(a, b) }) {
				m.Common = append(m.Common, a)
			}
		}
		if len(m.Common) > 0 {
			out.Matches = append(out.Matches, m)
		}
	}
	slices.SortFunc(out.Matches, func(a, b overlap) int {
		if len(a.Common) != len(b.Common) {
			return len(b.Common) - len(a.Common)
		}
		return strings.Compare(a.Login, b.Login)
	})
	if len(out.Matches) > 20 {
		out.Matches = out.Matches[:20]
	}
	return out
}
func init() { features["music"] = feature{apply: changeMusic, view: compare} }

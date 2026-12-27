package screen

import (
	"strings"
	"unicode"
)

// Expand unambiguous fan shorthand before searching the appropriate catalog.
// Avoid accepting a similarly titled sequel or a remake from a different year.
func expand(kind, title string) string {
	var alias string
	if kind == "movie" {
		alias = map[string]string{"tdk": "the dark knight", "tdkr": "the dark knight rises", "rotk": "the lord of the rings: the return of the king", "lotr": "the lord of the rings: the fellowship of the ring", "nwh": "spider-man: no way home", "spiderman no way home": "spider-man: no way home", "spider man no way home": "spider-man: no way home", "endgame": "avengers: endgame", "infinity war": "avengers: infinity war", "eeaao": "everything everywhere all at once", "tasm": "the amazing spider-man", "atsv": "spider-man: across the spider-verse", "itsv": "spider-man: into the spider-verse"}[title]
	} else {
		alias = map[string]string{"got": "game of thrones", "hotd": "house of the dragon", "twd": "the walking dead", "tlou": "the last of us", "himym": "how i met your mother", "bcs": "better call saul", "atla": "avatar: the last airbender", "jjk": "jujutsu kaisen", "aot": "attack on titan"}[title]
	}
	if alias != "" {
		return alias
	}
	return title
}
func titleKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, strings.TrimPrefix(strings.ToLower(s), "the "))
}

// MovieFailure maps errors to fixed chat text without exposing request URLs.
func MovieFailure(err error) string {
	switch err {
	case errRejected:
		return "OMDb rejected the movie key. The bot operator should check activation."
	case errBusy:
		return "OMDb is busy or rate limited. Try again later."
	default:
		return "No verified movie match. Try the full title and year, like ?movie Inception 2010."
	}
}

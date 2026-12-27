package nba

import (
	"strings"
	"time"
	"unicode"
)

// Accept common abbreviations from both ESPN and NBA.com. Match full team
// and city names separately, including cities with more than one franchise.
var nicknames = map[string]string{
	"nyk": "ny", "knicks": "ny", "newyorkknicks": "ny", "nyknicks": "ny",
	"brooklyn": "bkn", "brk": "bkn", "bk": "bkn", "nets": "bkn",
	"goldenstate": "gs", "gsw": "gs", "dubs": "gs", "warriors": "gs",
	"lakers": "lal", "lalakers": "lal", "clippers": "lac", "laclippers": "lac",
	"sas": "sa", "spurs": "sa", "nop": "no", "pels": "no", "pelicans": "no",
	"wsh": "was", "wizards": "was", "utah": "utah", "uta": "utah", "jazz": "utah",
	"cavs": "cle", "cavaliers": "cle", "sixers": "phi", "76ers": "phi", "mavs": "dal",
	"wolves": "min", "twolves": "min", "blazers": "por", "grizz": "mem", "raps": "tor",
	"thunder": "okc", "rockets": "hou", "celts": "bos", "celtics": "bos", "heat": "mia",
	"phx": "phx", "pho": "phx", "suns": "phx", "bucks": "mil", "hawks": "atl", "nuggets": "den",
	"hornets": "cha", "bulls": "chi", "pistons": "det", "pacers": "ind", "magic": "orl", "kings": "sac",
}

func teamKey(s string) string {
	key := strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
	if alias, ok := nicknames[key]; ok {
		return alias
	}
	return key
}

// Query resolves the date once so that a lookup crossing midnight still
// reads the day it actually fetched. All league calendar dates use ET.
func Query(args []string, now time.Time) (string, []string, error) {
	words := strings.Fields(strings.Join(args, " "))
	key := ""
	if len(words) > 0 {
		tail := strings.ToLower(words[len(words)-1])
		if _, e := day(tail, now); e == nil {
			key = tail
			words = words[:len(words)-1]
		} else if strings.Contains(tail, "-") && strings.Count(tail, "-") == 2 && tail[0] >= '0' && tail[0] <= '9' {
			return "", nil, errDate
		}
	}
	key, e := day(key, now)
	if len(words) > 0 {
		return key, []string{strings.Join(words, " "), key}, e
	}
	return key, []string{key}, e
}

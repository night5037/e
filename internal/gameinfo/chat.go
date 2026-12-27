package gameinfo

import (
	"strings"
	"unicode"
)

var gameAliases = map[string]string{
	"cs": "counter-strike 2", "cs2": "counter-strike 2", "csgo": "counter-strike 2", "cs:go": "counter-strike 2", "counter strike": "counter-strike 2", "counter strike 2": "counter-strike 2",
	"dota": "dota 2", "dota2": "dota 2", "rdr2": "red dead redemption 2", "rdr 2": "red dead redemption 2", "red dead 2": "red dead redemption 2",
	"gta5": "grand theft auto v enhanced", "gta 5": "grand theft auto v enhanced", "gta v": "grand theft auto v enhanced", "gtav": "grand theft auto v enhanced", "grand theft auto v": "grand theft auto v enhanced",
	"tf2": "team fortress 2", "dbd": "dead by daylight", "bg3": "baldur's gate 3", "eldenring": "elden ring", "pubg": "pubg: battlegrounds", "apex": "apex legends",
	"ow2": "overwatch 2", "bo3": "call of duty: black ops iii", "bo2": "call of duty: black ops ii", "gtasa": "grand theft auto: san andreas", "gmod": "garry's mod", "l4d2": "left 4 dead 2", "cp2077": "cyberpunk 2077",
}

func titleKey(s string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			return unicode.ToLower(r)
		}
		return -1
	}, s)
}
func pokemonKey(s string) string {
	s = strings.NewReplacer(".", "", "'", "", "’", "", "♀", "-f", "♂", "-m", ":", "").Replace(strings.ToLower(s))
	return strings.Join(strings.Fields(s), "-")
}

// RefreshKey disambiguates Steam titles, numeric IDs and player-count
// requests without changing the dashboard's numeric ID shortcut.
func RefreshKey(name, term string) string {
	switch name {
	case "steamplayers":
		return "players:" + term
	case "pokemon":
		return "pokemon:" + term
	default:
		return "game:" + term
	}
}

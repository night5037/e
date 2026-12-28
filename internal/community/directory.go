package community

import (
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/commands/api"
	"github.com/night5037/e/internal/live"
	"net/http"
	"strings"
)

type entry struct {
	api.Spec
	Live    bool   `json:"live"`
	Example string `json:"example"`
}

func directory(m *http.ServeMux) {
	examples := command.Examples()
	var rows []entry
	for _, c := range command.Specs() {
		if c.Stage == api.Preview && c.Category != "Polls" && c.Category != "Community" {
			example := examples[c.Number-1]
			if strings.Contains(" "+live.Names+" ", " "+c.Name+" ") {
				c = command.LiveSpec(c)
				switch c.Name {
				case "whoknows":
					example = "?wk Benji Blue Bills"
				case "topartists":
					example = "?topartists"
				case "toptracks":
					example = "?topsongs"
				case "linklastfm":
					example = "?linkfm username"
				case "cookie":
					example = "?cookie"
				case "quiet":
					example = "?mute 10m"
				case "remind":
					example = "?reminder 30m stretch"
				case "nba":
					example = "?nba Knicks"
				case "offlinerscore":
					example = "?os"
				}
				example = command.DisplayDates(example)
			}

			rows = append(rows, entry{c, strings.Contains(" "+live.Names+" ", " "+c.Name+" "), example})
		}
	}
	m.HandleFunc("GET /api/v1/commands", func(w http.ResponseWriter, r *http.Request) { jsonReply(w, rows) })
}

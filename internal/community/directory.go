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
		if c.Stage == api.Preview {
			rows = append(rows, entry{c, strings.Contains(" "+live.Names+" ", " "+c.Name+" "), examples[c.Number-1]})
		}
	}
	m.HandleFunc("GET /api/v1/commands", func(w http.ResponseWriter, r *http.Request) { jsonReply(w, rows) })
}

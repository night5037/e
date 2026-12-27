package community

import (
	"encoding/json"
	"github.com/night5037/e/internal/command"
	"net/http/httptest"
	"testing"
)

func TestDirectory(t *testing.T) {
	h := Handler(Config{})
	for _, p := range []string{"/state", "/try", "/quit", "/diagnostics", "/profile", "/settings", "/channel.local.json", "/operator", "/backups"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", p, nil))
		if w.Code != 404 {
			t.Errorf("%s exposed", p)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "/api/v1/commands", nil))
	var rows []entry
	if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != len(command.ActiveNames()) {
		t.Fatal(len(rows), len(command.ActiveNames()))
	}
	for _, c := range rows {
		p, e := command.Parse(command.Input{Text: c.Example})
		if e != nil || p.Command.Name != c.Name || c.Stage != "Preview" {
			t.Errorf("%s invalid example %s", c.Name, c.Example)
		}
	}
}

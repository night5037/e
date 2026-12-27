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
	if json.Unmarshal(w.Body.Bytes(), &rows) != nil || len(rows) != len(command.ActiveNames())-8 {
		t.Fatal(len(rows), len(command.ActiveNames()))
	}
	for _, c := range rows {
		parse := command.Parse
		if c.Live {
			parse = command.LiveParse
		}
		p, e := parse(command.Input{Text: c.Example})
		if e != nil || p.Command.Name != c.Name || c.Stage != "Preview" {
			t.Errorf("%s invalid example %s", c.Name, c.Example)
		}
	}
}

func TestPublicBoundary(t *testing.T) {
	h := Handler(Config{Origin: "https://example.org", Version: "demo"})
	for _, path := range []string{"/api/v1/archive", "/api/v1/commands", "/api/v1/status"} {
		for _, method := range []string{"GET", "POST"} {
			req := httptest.NewRequest(method, "https://example.org"+path, nil)
			w := httptest.NewRecorder()
			h.ServeHTTP(w, req)
			if method == "GET" && (w.Code != 200 || !json.Valid(w.Body.Bytes())) || method == "POST" && w.Code != 405 {
				t.Fatal(method, path, w.Code)
			}
		}
	}
	for _, path := range []string{"/member/data", "/pictures/", "/auth/login", "/try", "/settings/help/on", "/operator", "/diagnostics", "/state", "/quit"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("GET", "https://example.org"+path, nil))
		if w.Code < 300 {
			t.Fatal(path, w.Code)
		}
	}
	w := httptest.NewRecorder()
	h.ServeHTTP(w, httptest.NewRequest("GET", "https://wrong.example/", nil))
	if w.Code != 403 {
		t.Fatal("host mismatch")
	}
}

// Package member provides a temporary, authenticated space separate from chat.
// No operator controls, tokens or simulated user records enter this store.
package member

import (
	"embed"
	"encoding/json"
	"io"
	"net/http"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/night5037/e/internal/yrg"
)

//go:embed ui/*
var assets embed.FS

type profile struct {
	expiry *time.Timer
	login  string
	last   time.Time
	listed bool
	saved  map[string]time.Time
	data   map[string]any
}
type store struct {
	mu      sync.Mutex
	members map[string]*profile
}
type change struct {
	Action, Value string
	Number        int64
}
type feature struct {
	apply func(*profile, change, time.Time) bool
	view  func(*profile, map[string]*profile, time.Time) any
}

// Extensions register at package initialization. All operations run under mu.
var features = map[string]feature{}

func Register(mux *http.ServeMux, origin string, user func(*http.Request) (string, string, string)) {
	s := store{members: make(map[string]*profile)}
	mux.HandleFunc("/member/", func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "private, no-store")
		h.Set("Content-Security-Policy", "default-src 'self'; object-src 'none'; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("Referrer-Policy", "no-referrer")
		path := strings.TrimPrefix(r.URL.Path, "/member/")
		if origin == "" || user == nil {
			http.Error(w, "Member sign-in is unavailable.", 503)
			return
		}
		if r.Method != "GET" && r.Method != "POST" {
			http.Error(w, "Method denied", 405)
			return
		}
		if r.Method == "POST" && (path != "data" || r.Header.Get("Origin") != origin || r.Header.Get("Content-Type") != "application/json") {
			http.Error(w, "Request denied", 403)
			return
		}
		id, login, _ := user(r)
		if id == "" || login == "" {
			if r.Method == "GET" && path == "" {
				http.Redirect(w, r, "/", http.StatusSeeOther)
				return
			}
			http.Error(w, "Sign in again.", 401)
			return
		}
		if path != "data" {
			if path == "" {
				path = "member.html"
			}
			if strings.Contains(path, "/") {
				http.NotFound(w, r)
				return
			}
			body, err := assets.ReadFile("ui/" + path)
			if err != nil {
				http.NotFound(w, r)
				return
			}
			switch {
			case strings.HasSuffix(path, ".js"):
				h.Set("Content-Type", "text/javascript; charset=utf-8")
			case strings.HasSuffix(path, ".css"):
				h.Set("Content-Type", "text/css; charset=utf-8")
			default:
				h.Set("Content-Type", "text/html; charset=utf-8")
			}
			w.Write(body)
			return
		}
		var c change
		if r.Method == "POST" {
			if r.Header.Get("X-Member") != login {
				http.Error(w, "Account changed. Reload.", 403)
				return
			}
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 2048))
			d.DisallowUnknownFields()
			if d.Decode(&c) != nil || d.Decode(new(any)) != io.EOF || c.Action == "" {
				http.Error(w, "Invalid request.", 400)
				return
			}
		}
		body, status := s.process(id, login, c, time.Now().UTC())
		if status != 200 {
			http.Error(w, http.StatusText(status), status)
			return
		}
		h.Set("Content-Type", "application/json")
		w.Write(body)
	})
}
func (s *store) process(id, login string, c change, now time.Time) ([]byte, int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	for k, p := range s.members {
		if now.Sub(p.last) >= 24*time.Hour {
			s.remove(k)
		}
	}
	p := s.members[id]
	if p == nil {
		p = &profile{saved: map[string]time.Time{}, data: map[string]any{}}
	}
	p.login = login
	switch c.Action {
	case "":
	case "erase":
		s.remove(id)
		return []byte("{}"), 200
	case "list", "hide":
		p.listed = c.Action == "list"
	case "save", "remove":
		if !slices.ContainsFunc(yrg.Cards, func(card yrg.Card) bool { return card.Key == c.Value }) {
			return nil, 400
		}
		if c.Action == "remove" {
			delete(p.saved, c.Value)
		} else if _, exists := p.saved[c.Value]; !exists {
			p.saved[c.Value] = now
		}
	default:
		name, _, _ := strings.Cut(c.Action, ".")
		ext := features[name]
		if ext.apply == nil || !ext.apply(p, c, now) {
			return nil, 400
		}
	}
	if c.Action != "" {
		if s.members[id] == nil && len(s.members) >= 512 {
			return nil, 503
		}
		p.last = now
		s.members[id] = p
		s.schedule(id, p)
	}
	type entry struct {
		Login string
		Count int
	}
	board := []entry{}
	for _, q := range s.members {
		if q.listed {
			board = append(board, entry{q.login, len(q.saved)})
		}
	}
	slices.SortFunc(board, func(a, b entry) int {
		if a.Count != b.Count {
			return b.Count - a.Count
		}
		return strings.Compare(a.Login, b.Login)
	})
	var keys []string
	for _, c := range yrg.Cards {
		keys = append(keys, c.Key)
	}
	out := map[string]any{"login": login, "listed": p.listed, "saved": p.saved, "keys": keys, "board": board, "now": now}
	for name, ext := range features {
		out[name] = ext.view(p, s.members, now)
	}
	body, err := json.Marshal(out)
	if err != nil {
		return nil, 500
	}
	return body, 200
}

// The store owns one timer per active profile. Removing an old generation
// must not remove a newly created profile with the same Twitch ID.
func (s *store) remove(id string) {
	if p := s.members[id]; p != nil && p.expiry != nil {
		p.expiry.Stop()
	}
	delete(s.members, id)
}
func (s *store) schedule(id string, p *profile) {
	if p.expiry != nil {
		p.expiry.Stop()
	}
	var timer *time.Timer
	timer = time.AfterFunc(24*time.Hour, func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if current := s.members[id]; current != nil && current.expiry == timer {
			s.remove(id)
		}
	})
	p.expiry = timer
}

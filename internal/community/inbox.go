package community

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/night5037/e/internal/config"
)

type suggestion struct {
	Year                 int
	Topic, Story, Source string
}

func (s suggestion) valid() bool {
	if s.Year < 2017 || s.Year > time.Now().UTC().Year() || len(s.Topic) < 2 || len(s.Topic) > 80 || len(s.Story) < 15 || len(s.Story) > 1200 || len(s.Source) > 400 {
		return false
	}
	if strings.IndexFunc(s.Topic+s.Story+s.Source, unicode.IsControl) >= 0 || strings.ContainsAny(s.Topic+s.Story, "@<>") || strings.Contains(s.Topic+s.Story, "://") {
		return false
	}
	u, e := url.Parse(s.Source)
	if e != nil || u.User != nil || u.Scheme != "https" || len(u.Path) < 2 {
		return false
	}
	switch strings.TrimPrefix(strings.ToLower(u.Host), "www.") {
	case "youtube.com", "youtu.be", "twitch.tv", "clips.twitch.tv", "reddit.com", "x.com", "twitter.com":
		return true
	}
	return false
}

// Pending suggestions never enter Archive or chat. The server does not fetch links.
func inbox(m *http.ServeMux, c Config, user func(*http.Request) (string, string, string)) {
	if c.InboxPath == "" || c.Origin == "" {
		return
	}
	var mu sync.Mutex
	var recent []time.Time
	m.HandleFunc("/api/v1/lore-inbox", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "private, no-store")
		review := r.Method == "GET" || r.Method == "DELETE"
		if review {
			if _, _, role := user(r); role != "owner" {
				http.Error(w, "Private", 403)
				return
			}
		}
		if r.Method != "GET" {
			if r.Method != "POST" && r.Method != "DELETE" {
				w.WriteHeader(405)
				return
			}
			if r.Header.Get("Origin") != c.Origin || r.Header.Get("Content-Type") != "application/json" {
				w.WriteHeader(403)
				return
			}
		}
		var s suggestion
		if r.Method != "GET" {
			d := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
			d.DisallowUnknownFields()
			if d.Decode(&s) != nil || d.Decode(&struct{}{}) != io.EOF {
				w.WriteHeader(400)
				return
			}
			s.Story = strings.Join(strings.Fields(s.Story), " ")
			s.Topic = strings.Join(strings.Fields(s.Topic), " ")
			s.Source = strings.TrimSpace(s.Source)
			if !s.valid() {
				w.WriteHeader(400)
				return
			}
		}
		mu.Lock()
		defer mu.Unlock()
		now := time.Now()
		for len(recent) > 0 && now.Sub(recent[0]) >= time.Minute {
			recent = recent[1:]
		}
		if !review && len(recent) >= 15 {
			w.WriteHeader(429)
			return
		}
		rows := []suggestion{}
		raw, err := os.ReadFile(c.InboxPath)
		if !os.IsNotExist(err) && (err != nil || json.Unmarshal(raw, &rows) != nil) {
			w.WriteHeader(503)
			return
		}
		if r.Method == "GET" {
			jsonReply(w, rows)
			return
		}
		found := -1
		for i, x := range rows {
			if x == s {
				found = i
				break
			}
		}
		if review {
			if found < 0 {
				w.WriteHeader(404)
				return
			}
			rows = append(rows[:found], rows[found+1:]...)
		} else {
			recent = append(recent, now)
			if found >= 0 {
				w.WriteHeader(202)
				return
			}
			if len(rows) >= 500 {
				w.WriteHeader(503)
				return
			}
			rows = append(rows, s)
		}
		if config.WriteLocal(c.InboxPath, rows) != nil {
			w.WriteHeader(503)
			return
		}
		w.WriteHeader(202)
	})
}

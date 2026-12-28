package community

import (
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/night5037/e/internal/commands/archive"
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
	if e != nil || strings.IndexFunc(s.Source, unicode.IsSpace) >= 0 || u.User != nil || u.Scheme != "https" || len(u.Path) < 2 {
		return false
	}
	switch strings.TrimPrefix(strings.ToLower(u.Host), "www.") {
	case "youtube.com", "youtu.be", "twitch.tv", "clips.twitch.tv", "reddit.com", "x.com", "twitter.com":
		return true
	}
	return false
}

// Both entry points share the lock, rate limit, and persistent review queue.
// No submitted URL is fetched and no suggestion is automatically published.
type LoreInbox struct {
	path   string
	mu     sync.Mutex
	recent []time.Time
}

func NewLoreInbox(path string) *LoreInbox { return &LoreInbox{path: path} }

func (b *LoreInbox) apply(method string, s suggestion) ([]suggestion, int) {
	if method != "GET" {
		s.Story = strings.Join(strings.Fields(s.Story), " ")
		s.Topic = strings.Join(strings.Fields(s.Topic), " ")
		s.Source = strings.TrimSpace(s.Source)
		if !s.valid() {
			return nil, 400
		}
	}
	b.mu.Lock()
	defer b.mu.Unlock()
	now := time.Now()
	for len(b.recent) > 0 && now.Sub(b.recent[0]) >= time.Minute {
		b.recent = b.recent[1:]
	}
	if method == "POST" && len(b.recent) >= 15 {
		return nil, 429
	}
	rows := []suggestion{}
	raw, err := os.ReadFile(b.path)
	if !os.IsNotExist(err) && (err != nil || json.Unmarshal(raw, &rows) != nil) {
		return nil, 503
	}
	if method == "GET" {
		return rows, 200
	}
	found := -1
	for i, x := range rows {
		if x == s {
			found = i
			break
		}
	}
	switch method {
	case "DELETE":
		if found < 0 {
			return nil, 404
		}
		rows = append(rows[:found], rows[found+1:]...)
	case "POST":
		b.recent = append(b.recent, now)
		if found >= 0 {
			return nil, 202
		}
		if len(rows) >= 500 {
			return nil, 503
		}
		rows = append(rows, s)
	default:
		return nil, 405
	}
	if config.WriteLocal(b.path, rows) != nil {
		return nil, 503
	}
	return nil, 202
}

// Accept year + free text + evidence, with an optional explicit topic.
func (b *LoreInbox) SubmitChat(text string) string {
	text = strings.Join(strings.Fields(text), " ")
	year, rest, ok := strings.Cut(text, " ")
	n, err := strconv.Atoi(year)
	if !ok || len(year) != 4 || err != nil || n < 2017 || n > time.Now().UTC().Year() {
		return archive.LoreFormReply
	}
	rest = strings.TrimSpace(strings.TrimPrefix(rest, "|"))
	i := strings.LastIndex(rest, "https://")
	if i < 1 || (rest[i-1] != ' ' && rest[i-1] != '|') {
		return archive.LoreFormReply
	}
	source := rest[i:]
	body := strings.TrimSpace(strings.TrimSuffix(strings.TrimSpace(rest[:i]), "|"))
	topic, story, explicit := strings.Cut(body, "|")
	if !explicit {
		story = body
		topic = ""
		for _, word := range strings.Fields(story) {
			if len(topic)+len(word)+1 > 65 {
				break
			}
			topic = strings.TrimSpace(topic + " " + word)
		}
		if len(topic) < 2 {
			topic = "YRG " + year
		}
	}
	_, status := b.apply("POST", suggestion{Year: n, Topic: topic, Story: story, Source: source})
	switch status {
	case 202:
		return "Lore submitted for review. Thanks! It won’t enter the archive until approved."
	case 429:
		return "Lots of lore submissions right now. Try again in a minute."
	case 400:
		return "Use a public story of at least 15 characters without @mentions, then one HTTPS link from YouTube, Twitch, Reddit or X. " + archive.LoreFormReply
	default:
		return "Couldn’t save the lore submission. Please retry later."
	}
}

func inbox(m *http.ServeMux, c Config, user func(*http.Request) (string, string, string)) {
	if c.Inbox == nil || c.Inbox.path == "" || c.Origin == "" {
		return
	}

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
		}
		rows, status := c.Inbox.apply(r.Method, s)
		if status == 200 {
			jsonReply(w, rows)
			return
		}
		w.WriteHeader(status)
	})
}

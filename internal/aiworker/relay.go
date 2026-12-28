// Package aiworker connects a single, authenticated, outbound desktop worker.
// Questions only exist for the lifetime of a waiting chat request.
package aiworker

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
	"unicode"
)

type job struct {
	answered bool
	ID       string `json:"id"`
	Question string `json:"question"`
	reply    chan string
}
type Relay struct {
	mu      sync.Mutex
	waiting chan *job
	current *job
}

var Default Relay

const Offline = "AI worker offline. I can still help with YRG lore, chat terms, commands and math."

func (b *Relay) Status() string {
	b.mu.Lock()
	defer b.mu.Unlock()
	if b.current != nil {
		return "Busy"
	}
	if b.waiting != nil {
		return "Ready"
	}
	return "Offline"
}

var unsafe = regexp.MustCompile("(?i)@|://|www[.]|[a-z0-9-]+[.][a-z]{2,}\\b|password|token|api[ _-]?key|secret|[0-9]{6}")

func (b *Relay) Ask(ctx context.Context, q string) string {
	if len(q) > 500 || strings.TrimSpace(q) == "" || unsafe.MatchString(q) {
		return "Use a short public question without links or private details."
	}
	if CloudStatus() != "Disabled" {
		return openAI.ask(ctx, q)
	}
	b.mu.Lock()
	if b.current != nil {
		b.mu.Unlock()
		return "AI is busy. Try again shortly."
	}
	if b.waiting == nil || ctx.Err() != nil {
		b.mu.Unlock()
		return Offline
	}
	var nonce [16]byte
	rand.Read(nonce[:])
	j := &job{ID: hex.EncodeToString(nonce[:]), Question: q, reply: make(chan string, 1)}
	b.current = j
	b.waiting <- j
	b.waiting = nil
	b.mu.Unlock()
	defer func() { b.mu.Lock(); b.current = nil; b.mu.Unlock() }()
	ctx, cancel := context.WithTimeout(ctx, 8*time.Second)
	defer cancel()
	select {
	case answer := <-j.reply:
		a := strings.Join(strings.Fields(answer), " ")
		if !validAnswer(a) {
			return "AI couldn't return a safe reply. Try rephrasing."
		}
		return "AI • " + a
	case <-ctx.Done():
		return "AI timed out. Try again shortly."
	}
}
func (b *Relay) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	key := strings.TrimSpace(os.Getenv("RAGEGPT_AI_WORKER_TOKEN"))
	if len(key) < 32 || subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+key)) != 1 {
		http.NotFound(w, r)
		return
	}
	switch r.Method {
	case "GET":
		ch := make(chan *job, 1)
		b.mu.Lock()
		if b.waiting != nil || b.current != nil {
			b.mu.Unlock()
			w.WriteHeader(409)
			return
		}
		b.waiting = ch
		b.mu.Unlock()
		defer func() {
			b.mu.Lock()
			if b.waiting == ch {
				b.waiting = nil
			}
			b.mu.Unlock()
		}()
		select {
		case j := <-ch:
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(j)
		case <-r.Context().Done():
		case <-time.After(4 * time.Second):
			w.WriteHeader(204)
		}
	case "POST":
		var data struct{ ID, Answer string }
		if json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&data) != nil {
			w.WriteHeader(400)
			return
		}
		b.mu.Lock()
		defer b.mu.Unlock()
		if b.current == nil || data.ID != b.current.ID || b.current.answered {
			w.WriteHeader(409)
			return
		}
		select {
		case b.current.reply <- data.Answer:
			b.current.answered = true
			w.WriteHeader(204)
		default:
			w.WriteHeader(409)
		}
	default:
		w.WriteHeader(405)
	}
}

func validAnswer(a string) bool {
	return !(a == "" || unsafe.MatchString(a) || strings.ContainsAny(a[:1], "/.!?") || strings.IndexFunc(a, func(r rune) bool { return unicode.IsControl(r) || unicode.Is(unicode.Cf, r) }) >= 0)
}

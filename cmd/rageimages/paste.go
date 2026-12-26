package main

import (
	"crypto/subtle"
	"encoding/json"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

type paste struct {
	body  string
	until time.Time
	timer *time.Timer
}

func (s *service) pasteRoutes(m *http.ServeMux) {
	var mu sync.Mutex
	items := map[string]paste{}
	m.HandleFunc("POST /pastes", func(w http.ResponseWriter, r *http.Request) {
		if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
			http.Error(w, "Check session token", 401)
			return
		}
		if !s.review.admit(time.Now(), false) {
			http.Error(w, "Retry later", 429)
			return
		}
		duration := map[string]time.Duration{"10m": 10 * time.Minute, "1h": time.Hour, "24h": 24 * time.Hour}[r.Header.Get("X-Expiry")]
		if duration == 0 {
			http.Error(w, "Choose 10m, 1h or 24h", 400)
			return
		}
		body, err := io.ReadAll(http.MaxBytesReader(w, r.Body, 32768))
		if err != nil || !utf8.Valid(body) || strings.TrimSpace(string(body)) == "" || strings.ContainsRune(string(body), 0) {
			http.Error(w, "Enter up to 32 KiB of plain text", 400)
			return
		}
		id := secret(16)
		until := time.Now().Add(duration)
		mu.Lock()
		if len(items) >= 100 {
			mu.Unlock()
			http.Error(w, "Paste limit reached", 507)
			return
		}
		items[id] = paste{string(body), until, time.AfterFunc(duration, func() { mu.Lock(); delete(items, id); mu.Unlock() })}
		mu.Unlock()
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(201)
		json.NewEncoder(w).Encode(map[string]string{"url": origin + "/p/" + id, "expires": until.UTC().Format(time.RFC3339)})
	})
	handle := func(w http.ResponseWriter, r *http.Request) {
		remove := r.Method == "DELETE"
		if remove && subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
			http.Error(w, "Check session token", 401)
			return
		}
		id := r.PathValue("id")
		mu.Lock()
		p, ok := items[id]
		if ok && (remove || !time.Now().Before(p.until)) {
			delete(items, id)
			p.timer.Stop()
		}
		mu.Unlock()
		if !ok || !time.Now().Before(p.until) {
			http.NotFound(w, r)
			return
		}
		if remove {
			w.WriteHeader(204)
			return
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
		io.WriteString(w, p.body)
	}
	m.HandleFunc("GET /p/{id}", handle)
	m.HandleFunc("DELETE /p/{id}", handle)
}

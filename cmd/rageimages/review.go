package main

import (
	"crypto/subtle"
	"encoding/json"
	"net/http"
	"os"
	"slices"
	"sync"
	"time"
)

type reviewQueue struct {
	mu               sync.Mutex
	uploads, reports []time.Time
	pending          map[string]string
}

func (q *reviewQueue) admit(now time.Time, report bool) bool {
	q.mu.Lock()
	defer q.mu.Unlock()
	times := &q.uploads
	maxCount := 20
	if report {
		times = &q.reports
		maxCount = 10
	}
	for len(*times) > 0 && !(*times)[0].Add(time.Minute).After(now) {
		*times = (*times)[1:]
	}
	if len(*times) >= maxCount {
		return false
	}
	*times = append(*times, now)
	return true
}
func (s *service) report(w http.ResponseWriter, r *http.Request) {
	if r.Header.Get("X-RageGPT-Report") != "1" {
		http.Error(w, "Missing report header", 400)
		return
	}
	if !s.review.admit(time.Now(), true) {
		http.Error(w, "Retry later", 429)
		return
	}
	var reason string
	if json.NewDecoder(http.MaxBytesReader(w, r.Body, 80)).Decode(&reason) != nil || !slices.Contains([]string{"privacy", "abuse", "other"}, reason) {
		http.Error(w, "Choose privacy, abuse or other", 400)
		return
	}
	f := s.open(r)
	if f == nil {
		http.NotFound(w, r)
		return
	}
	f.Close()
	q := &s.review
	q.mu.Lock()
	defer q.mu.Unlock()
	if q.pending == nil {
		q.pending = map[string]string{}
	}
	if len(q.pending) >= itemLimit {
		http.Error(w, "Review queue full", 429)
		return
	}
	q.pending[r.PathValue("id")] = reason
	w.WriteHeader(202)
}
func (s *service) moderate(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
		http.Error(w, "Check session token", 401)
		return
	}
	q := &s.review
	q.mu.Lock()
	defer q.mu.Unlock()
	if r.Method == "GET" {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(q.pending)
		return
	}
	id := r.PathValue("id")
	if _, ok := q.pending[id]; !ok {
		http.NotFound(w, r)
		return
	}
	if r.Method == "DELETE" {
		if f := s.open(r); f != nil {
			f.Close()
			if os.Remove(f.Name()) != nil {
				http.Error(w, "Could not delete", 500)
				return
			}
		}
	}
	delete(q.pending, id)
	w.WriteHeader(204)
}

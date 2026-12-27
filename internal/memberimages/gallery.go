// Package memberimages provides an authenticated, temporary private gallery.
// It has no shared links, persistent files or access to local image tools.
package memberimages

import (
	"bytes"
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"
	"net/http"
	"sort"
	"sync"
	"time"
)

const (
	maxFile    = 2 << 20
	capacity   = 32 << 20
	perMember  = 8
	totalSlots = 128
)

//go:embed gallery.html gallery.css gallery.js
var assets embed.FS

type details struct {
	Key            string
	Added, Expires time.Time
	Size           int
}
type photo struct {
	details
	owner, kind string
	data        []byte
	timer       *time.Timer
}
type gallery struct {
	mu    sync.Mutex
	items map[string]photo
	used  int
	busy  chan struct{}
	now   func() time.Time
}

// Register binds the gallery to the web session's immutable Twitch user ID.
// Even the site owner has no special read or deletion privileges.
func Register(mux *http.ServeMux, origin string, user func(*http.Request) (string, string, string)) {
	g := &gallery{items: make(map[string]photo), busy: make(chan struct{}, 1), now: time.Now}
	g.routes(mux, origin, user)
}
func (g *gallery) routes(mux *http.ServeMux, origin string, user func(*http.Request) (string, string, string)) {
	type action func(http.ResponseWriter, *http.Request, string)
	handle := func(pattern string, fn action) {
		mux.HandleFunc(pattern, func(w http.ResponseWriter, r *http.Request) {
			h := w.Header()
			h.Set("Cache-Control", "private, no-store")
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("Referrer-Policy", "no-referrer")
			h.Set("Cross-Origin-Resource-Policy", "same-origin")
			h.Set("Content-Security-Policy", "default-src 'self'; base-uri 'none'; frame-ancestors 'none'; object-src 'none'; form-action 'none'")
			if origin == "" || user == nil || ((r.Method == "POST" || r.Method == "DELETE") && r.Header.Get("Origin") != origin) {
				http.Error(w, "Forbidden", 403)
				return
			}
			id, _, _ := user(r)
			if id == "" {
				if r.URL.Path == "/pictures/" {
					http.Redirect(w, r, "/", http.StatusSeeOther)
					return
				}
				http.Error(w, "Sign in again to use the gallery.", 401)
				return
			}
			fn(w, r, id)
		})
	}
	for path, kind := range map[string]string{"gallery.html": "text/html; charset=utf-8", "gallery.css": "text/css; charset=utf-8", "gallery.js": "text/javascript; charset=utf-8"} {
		data, err := assets.ReadFile(path)
		if err != nil {
			panic(err)
		}
		if path == "gallery.html" {
			path = "{$}"
		}
		handle("GET /pictures/"+path, func(w http.ResponseWriter, r *http.Request, id string) {
			w.Header().Set("Content-Type", kind)
			w.Write(data)
		})
	}
	handle("GET /pictures/items", g.list)
	handle("POST /pictures/items", g.add)
	handle("GET /pictures/items/{key}", g.item)
	handle("DELETE /pictures/items/{key}", g.item)
}

// The timer releases memory even while idle. Check expiry on every operation
// too, so a delayed timer never authorizes an expired read.
func (g *gallery) remove(key string) {
	if p, ok := g.items[key]; ok {
		p.timer.Stop()
		g.used -= p.Size
		delete(g.items, key)
	}
}
func (g *gallery) prune(now time.Time) {
	for k, p := range g.items {
		if !p.Expires.After(now) {
			g.remove(k)
		}
	}
}
func (g *gallery) list(w http.ResponseWriter, r *http.Request, id string) {
	results := []details{}
	g.mu.Lock()
	g.prune(g.now())
	for _, p := range g.items {
		if p.owner == id {
			results = append(results, p.details)
		}
	}
	g.mu.Unlock()
	sort.Slice(results, func(i, j int) bool { return results[i].Added.After(results[j].Added) })
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(results)
}
func (g *gallery) item(w http.ResponseWriter, r *http.Request, id string) {
	key := r.PathValue("key")
	g.mu.Lock()
	g.prune(g.now())
	p, ok := g.items[key]
	allowed := ok && p.owner == id
	if allowed && r.Method == "DELETE" {
		g.remove(key)
	}
	g.mu.Unlock()
	if !allowed {
		http.NotFound(w, r)
		return
	}
	if r.Method == "DELETE" {
		w.WriteHeader(204)
		return
	}
	w.Header().Set("Content-Type", p.kind)
	w.Write(p.data)
}

func (g *gallery) add(w http.ResponseWriter, r *http.Request, id string) {
	ttl := map[string]time.Duration{"15m": 15 * time.Minute, "1h": time.Hour, "24h": 24 * time.Hour}[r.URL.Query().Get("ttl")]
	if ttl == 0 {
		http.Error(w, "Select an expiry time.", 400)
		return
	}
	kind := r.Header.Get("Content-Type")
	if kind != "image/jpeg" && kind != "image/png" {
		http.Error(w, "Choose a JPEG or PNG.", 415)
		return
	}
	// Keep the entire compressed read and decode within one worker.
	select {
	case g.busy <- struct{}{}:
		defer func() { <-g.busy }()
	default:
		http.Error(w, "An upload is in progress. Try again shortly.", 429)
		return
	}
	raw, err := io.ReadAll(http.MaxBytesReader(w, r.Body, maxFile))
	if err != nil {
		http.Error(w, "Upload failed. Maximum file size is 2 MiB.", 413)
		return
	}
	clean, err := normalize(raw, kind)
	if err != nil {
		http.Error(w, "Choose a valid JPEG or PNG within the size limits.", 422)
		return
	}
	var keyBytes [16]byte
	rand.Read(keyBytes[:])
	key := hex.EncodeToString(keyBytes[:])
	g.mu.Lock()
	now := g.now().UTC()
	g.prune(now)
	count := 0
	for _, p := range g.items {
		if p.owner == id {
			count++
		}
	}
	if count >= perMember || g.used+len(clean) > capacity || len(g.items) >= totalSlots {
		g.mu.Unlock()
		http.Error(w, "Gallery capacity reached. Delete an image or try later.", 409)
		return
	}
	timer := time.AfterFunc(ttl, func() { g.mu.Lock(); defer g.mu.Unlock(); g.remove(key) })
	g.items[key] = photo{details{key, now, now.Add(ttl), len(clean)}, id, kind, clean, timer}
	g.used += len(clean)
	g.mu.Unlock()
	w.WriteHeader(201)
}

var invalid = errors.New("invalid image")

type bounded struct{ buf bytes.Buffer }

func (b *bounded) Write(p []byte) (int, error) {
	if len(p) > maxFile-b.buf.Len() {
		return 0, invalid
	}
	return b.buf.Write(p)
}

// Decode and encode only pixels. Discard metadata, trailers and file names.
func normalize(raw []byte, kind string) ([]byte, error) {
	cfg, format, err := image.DecodeConfig(bytes.NewReader(raw))
	if err != nil || "image/"+format != kind || cfg.Width < 1 || cfg.Height < 1 || cfg.Width > 4096 || cfg.Height > 4096 || cfg.Width*cfg.Height > 4000000 {
		return nil, invalid
	}
	var out bounded
	switch kind {
	case "image/jpeg":
		im, e := jpeg.Decode(bytes.NewReader(raw))
		if e != nil {
			return nil, invalid
		}
		err = jpeg.Encode(&out, im, &jpeg.Options{Quality: 88})
	case "image/png":
		im, e := png.Decode(bytes.NewReader(raw))
		if e != nil {
			return nil, invalid
		}
		err = png.Encode(&out, im)
	default:
		return nil, invalid
	}
	if err != nil {
		return nil, invalid
	}
	return bytes.Clone(out.buf.Bytes()), nil
}

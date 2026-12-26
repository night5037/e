// Command rageimages runs an independent, loopback-only image service.
package main

import (
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"strconv"

	"io"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"

	"time"
)

const host = "127.0.0.1:37991"
const origin = "http://" + host
const maxInput = 5 << 20

type service struct {
	dir, token string
	busy       chan struct{}
	review     reviewQueue
}

func secret(n int) string { b := make([]byte, n); rand.Read(b); return hex.EncodeToString(b) }
func main() {
	root, err := os.UserConfigDir()
	if err != nil {
		log.Fatal("No user configuration directory")
	}
	dir := filepath.Join(root, "RageGPT-Images")
	if os.MkdirAll(dir, 0700) != nil {
		log.Fatal("Cannot create private image folder")
	}
	ln, err := net.Listen("tcp4", host)
	if err != nil {
		log.Fatal("Image port unavailable")
	}
	s := &service{dir, secret(32), make(chan struct{}, 1), reviewQueue{}}
	if _, err := s.usage(time.Now()); err != nil {
		log.Fatal("Cannot check local image storage")
	}
	go func() {
		timer := time.NewTicker(time.Hour)
		defer timer.Stop()
		for now := range timer.C {
			_, _ = s.usage(now)
		}
	}()
	server := http.Server{Handler: s.routes(), ReadTimeout: 15 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 30 * time.Second, MaxHeaderBytes: 8192, ErrorLog: log.New(io.Discard, "", 0)}
	fmt.Println("Local images", origin, "\nPrivate upload token for this session", s.token)
	if server.Serve(ln) != nil {
		log.Fatal("Image service stopped")
	}
}
func (s *service) routes() http.Handler {
	m := http.NewServeMux()
	serveUI(m)
	s.pasteRoutes(m)
	m.HandleFunc("POST /report/{id}", s.report)
	m.HandleFunc("GET /review", s.moderate)
	m.HandleFunc("POST /review/{id}", s.moderate)
	m.HandleFunc("DELETE /review/{id}", s.moderate)
	m.HandleFunc("GET /storage", s.usageView)
	m.HandleFunc("POST /upload", s.upload)
	m.HandleFunc("GET /i/{id}", s.read)
	m.HandleFunc("DELETE /delete/{id}/{key}", s.remove)
	m.HandleFunc("GET /delete/{id}/{key}", confirmDelete)
	m.HandleFunc("POST /delete/{id}/{key}", func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Origin") != origin {
			http.Error(w, "Use the local confirmation page", 403)
			return
		}
		s.remove(w, r)
	})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Cross-Origin-Resource-Policy", "same-origin")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; script-src 'self'; style-src 'self'; connect-src 'self'; img-src 'self' blob:; frame-ancestors 'none'; base-uri 'none'; form-action 'self'")
		if r.Host != host || r.Header.Get("Origin") != "" && r.Header.Get("Origin") != origin || r.Header.Get("Sec-Fetch-Site") == "cross-site" || r.URL.RawQuery != "" {
			http.Error(w, "Local access only", 403)
			return
		}
		m.ServeHTTP(w, r)
	})
}
func (s *service) upload(w http.ResponseWriter, r *http.Request) {
	if subtle.ConstantTimeCompare([]byte(r.Header.Get("Authorization")), []byte("Bearer "+s.token)) != 1 {
		http.Error(w, "Check session token", 401)
		return
	}
	if !s.review.admit(time.Now(), false) {
		http.Error(w, "Retry later", 429)
		return
	}
	select {
	case s.busy <- struct{}{}:
		defer func() { <-s.busy }()
	default:
		http.Error(w, "Retry later", 429)
		return
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxInput+65536)
	mr, err := r.MultipartReader()
	if err != nil {
		http.Error(w, "Use multipart", 400)
		return
	}
	part, err := mr.NextPart()
	if err != nil || part.FormName() != "file" {
		http.Error(w, "Expected file", 400)
		return
	}
	data, err := io.ReadAll(io.LimitReader(part, maxInput+1))
	if err != nil || len(data) > maxInput {
		http.Error(w, "Limit 5 MiB", 413)
		return
	}
	if _, err := mr.NextPart(); err != io.EOF {
		http.Error(w, "One file only", 400)
		return
	}
	maxSide := 0
	if raw := r.Header.Get("X-Image-Max-Side"); raw != "" {
		maxSide, err = strconv.Atoi(raw)
		if err != nil || maxSide < 1 || maxSide > 8192 {
			http.Error(w, "Choose a side from 1 to 8192", 400)
			return
		}
	}
	pixels, err := normalize(data, r.Header.Get("X-Image-Format"), maxSide)
	if err != nil {
		http.Error(w, "Invalid or oversized image or unsupported conversion", 415)
		return
	}
	// Re-encode only pixels. Neither the supplied filename nor metadata survives.
	if !s.room(len(pixels) + sha256.Size) {
		http.Error(w, "Storage limit reached", 507)
		return
	}
	id, key := secret(16), secret(32)
	digest := sha256.Sum256([]byte(key))
	file, err := os.CreateTemp(s.dir, ".pending-")
	if err != nil {
		http.Error(w, "Storage unavailable", 507)
		return
	}
	defer os.Remove(file.Name())
	if _, err = file.Write(digest[:]); err == nil {
		_, err = file.Write(pixels)
	}
	if closeErr := file.Close(); err != nil || closeErr != nil || os.Rename(file.Name(), filepath.Join(s.dir, id+".v2")) != nil {
		http.Error(w, "Storage unavailable", 507)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(201)
	json.NewEncoder(w).Encode(map[string]string{"url": origin + "/i/" + id, "delete_url": origin + "/delete/" + id + "/" + key})
}
func (s *service) open(r *http.Request) *os.File {
	id := r.PathValue("id")
	if !validID(id) {
		return nil
	}
	for _, suffix := range []string{".v2", ""} {
		path := filepath.Join(s.dir, id+suffix)
		info, err := os.Lstat(path)
		if os.IsNotExist(err) {
			continue
		}
		if err != nil || !info.Mode().IsRegular() || expired(info, time.Now()) {
			return nil
		}
		f, err := os.Open(path)
		if err != nil {
			return nil
		}
		return f
	}
	return nil
}
func (s *service) read(w http.ResponseWriter, r *http.Request) {
	f := s.open(r)
	if f == nil {
		http.NotFound(w, r)
		return
	}
	defer f.Close()
	if _, err := f.Seek(sha256.Size, io.SeekStart); err != nil {
		http.NotFound(w, r)
		return
	}
	var header [512]byte
	n, err := f.Read(header[:])
	if err != nil {
		http.NotFound(w, r)
		return
	}
	kind := http.DetectContentType(header[:n])
	if kind != "image/png" && kind != "image/jpeg" && kind != "image/gif" {
		http.NotFound(w, r)
		return
	}
	w.Header().Set("Content-Type", kind)
	w.Write(header[:n])
	io.Copy(w, f)
}
func (s *service) remove(w http.ResponseWriter, r *http.Request) {
	f := s.open(r)
	if f == nil {
		http.NotFound(w, r)
		return
	}
	var expected [sha256.Size]byte
	_, err := io.ReadFull(f, expected[:])
	f.Close()
	got := sha256.Sum256([]byte(r.PathValue("key")))
	if err != nil || subtle.ConstantTimeCompare(expected[:], got[:]) != 1 || os.Remove(f.Name()) != nil {
		http.NotFound(w, r)
		return
	}
	if r.Method == http.MethodPost {
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

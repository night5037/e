package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"image"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
)

func TestUpload(t *testing.T) {
	s := &service{t.TempDir(), "new", make(chan struct{}, 1), reviewQueue{}}
	h := s.routes()
	do := func(method, url, token string, data []byte, want int) []byte {
		t.Helper()
		var body bytes.Buffer
		m := multipart.NewWriter(&body)
		p, _ := m.CreateFormFile("file", "../../file.png")
		p.Write(data)
		m.Close()
		r := httptest.NewRequest(method, url, &body)
		r.Header.Set("Authorization", "Bearer "+token)
		r.Header.Set("Content-Type", m.FormDataContentType())
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s got %d want %d", method, w.Code, want)
		}
		return w.Body.Bytes()
	}
	var b bytes.Buffer
	png.Encode(&b, image.NewRGBA(image.Rect(0, 0, 2, 2)))
	b.WriteString("trailing metadata")
	do("POST", origin+"/upload", "old", b.Bytes(), 401)
	do("POST", "http://other.invalid/upload", "new", b.Bytes(), 403)
	do("POST", origin+"/upload", "new", []byte("<svg/>"), 415)
	do("POST", origin+"/upload", "new", make([]byte, maxInput+1), 413)
	var v map[string]string
	if json.Unmarshal(do("POST", origin+"/upload", "new", b.Bytes(), 201), &v) != nil {
		t.Fatal("response")
	}
	u, d := v["url"], v["delete_url"]
	do("DELETE", d+"x", "", nil, 404)
	do("GET", d, "", nil, 200)
	do("POST", d, "", nil, 403)
	data := do(http.MethodGet, u, "", nil, 200)
	if _, err := png.Decode(bytes.NewReader(data)); err != nil || bytes.Contains(data, []byte("metadata")) {
		t.Fatal("pixel conversion")
	}
	do("DELETE", d, "", nil, 204)
	do("GET", u, "", nil, 404)
	do("DELETE", d, "", nil, 404)
}
func TestBrowserConfirmation(t *testing.T) {
	s := &service{t.TempDir(), "new", make(chan struct{}, 1), reviewQueue{}}
	h := s.routes()
	id, key := secret(16), secret(32)
	digest := sha256.Sum256([]byte(key))
	file := filepath.Join(s.dir, id)
	if err := os.WriteFile(file, digest[:], 0600); err != nil {
		t.Fatal(err)
	}
	for _, method := range []string{"GET", "POST"} {
		r := httptest.NewRequest(method, origin+"/delete/"+id+"/"+key, nil)
		r.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		_, err := os.Stat(file)
		if method == "GET" && (err != nil || w.Code != 200 || bytes.Contains(w.Body.Bytes(), []byte(key))) {
			t.Fatal("unsafe preview")
		}
		if method == "POST" && (!os.IsNotExist(err) || w.Code != 303) {
			t.Fatal("confirmation failed")
		}
	}
}

package webidentity

import (
	"bytes"
	"encoding/json"
	"image"
	"image/png"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/member"
	"github.com/night5037/e/internal/memberimages"
)

// Exercise the same session resolver for both private services. The website
// owner's role should never imply access to another member's records.
func TestWebsiteAccountBoundaries(t *testing.T) {
	auth := New(site, "app", "42")
	mux := http.NewServeMux()
	auth.Register(mux)
	member.Register(mux, site, auth.User)
	memberimages.Register(mux, site, auth.User)
	expires := time.Now().Add(time.Minute)
	auth.sessions["first"] = session{"42", "host", expires}
	auth.sessions["second"] = session{"77", "reader", expires}
	auth.sessions["stale"] = session{"77", "reader", time.Now().Add(-time.Hour)}
	call := func(token, method, path, login, kind string, body []byte, want int) []byte {
		t.Helper()
		r := httptest.NewRequest(method, site+path, bytes.NewReader(body))
		if token != "" {
			r.AddCookie(&http.Cookie{Name: sessionCookie, Value: token})
		}
		r.Header.Set("Origin", site)
		r.Header.Set("X-Member", login)
		r.Header.Set("Content-Type", kind)
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s for %q returned %d, want %d", method, path, token, w.Code, want)
		}
		if !strings.Contains(w.Header().Get("Cache-Control"), "no-store") {
			t.Fatalf("%s missing no-store", path)
		}
		return w.Body.Bytes()
	}
	read := func(token, path string, code int) []byte {
		t.Helper()
		return call(token, "GET", path, "", "", nil, code)
	}
	change := func(token, login, body string, code int) {
		t.Helper()
		call(token, "POST", "/member/data", login, "application/json", []byte(body), code)
	}
	for token, role := range map[string]string{"first": "owner", "second": "viewer"} {
		if !bytes.Contains(read(token, "/auth/session", 200), []byte(`"role":"`+role+`"`)) {
			t.Fatal("wrong role", token)
		}
		read(token, "/member/", 200)
		read(token, "/pictures/", 200)
	}
	for _, token := range []string{"", "stale"} {
		read(token, "/member/data", 401)
		read(token, "/pictures/items", 401)
	}
	change("second", "reader", `{"Action":"notes.add","Value":"reader-private"}`, 200)
	change("second", "reader", `{"Action":"save","Value":"yrg"}`, 200)
	change("second", "reader", `{"Action":"list"}`, 200)
	change("first", "reader", `{"Action":"erase"}`, 403)
	change("first", "host", `{"Action":"erase","UserID":"77"}`, 400)
	var view struct {
		Board []struct {
			Login string
			Count int
		}
		Saved map[string]time.Time
		Notes []struct{ Text string }
	}
	raw := read("first", "/member/data", 200)
	if json.Unmarshal(raw, &view) != nil || len(view.Board) != 1 || view.Board[0].Login != "reader" || view.Board[0].Count != 1 || len(view.Saved) != 0 || len(view.Notes) != 0 || bytes.Contains(raw, []byte("reader-private")) {
		t.Fatal("owner should only see consented aggregate")
	}
	change("second", "reader", `{"Action":"hide"}`, 200)
	if bytes.Contains(read("first", "/member/data", 200), []byte("reader")) {
		t.Fatal("listing remained visible")
	}
	if !bytes.Contains(read("second", "/member/data", 200), []byte("reader-private")) {
		t.Fatal("reader's own note missing")
	}
	var img bytes.Buffer
	if err := png.Encode(&img, image.NewRGBA(image.Rect(0, 0, 3, 3))); err != nil {
		t.Fatal(err)
	}
	call("second", "POST", "/pictures/items?ttl=15m", "", "image/png", img.Bytes(), 201)
	var photos []struct{ Key string }
	if json.Unmarshal(read("second", "/pictures/items", 200), &photos) != nil || len(photos) != 1 || photos[0].Key == "" {
		t.Fatal("viewer upload missing")
	}
	path := "/pictures/items/" + photos[0].Key
	if strings.TrimSpace(string(read("first", "/pictures/items", 200))) != "[]" {
		t.Fatal("cross-account image listing")
	}
	read("first", path, 404)
	call("first", "DELETE", path, "", "", nil, 404)
	read("second", path, 200)
	call("second", "DELETE", path, "", "", nil, 204)
	read("second", path, 404)
	change("second", "reader", `{"Action":"erase"}`, 200)
	if bytes.Contains(read("second", "/member/data", 200), []byte("reader-private")) {
		t.Fatal("erased note remained")
	}
	call("second", "POST", "/auth/logout", "", "", nil, 204)
	read("second", "/member/data", 401)
	read("second", "/pictures/items", 401)
	read("first", "/member/data", 200)
}

package memberimages

import (
	"bytes"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

const host = "https://example.test"

type client struct {
	t                 *testing.T
	mux               *http.ServeMux
	who, origin, kind string
}

func (c *client) send(method, path string, body []byte, want int) []byte {
	c.t.Helper()
	req := httptest.NewRequest(method, host+"/pictures/"+path, bytes.NewReader(body))
	req.Header.Set("Origin", c.origin)
	req.Header.Set("Content-Type", c.kind)
	w := httptest.NewRecorder()
	c.mux.ServeHTTP(w, req)
	if w.Code != want || w.Header().Get("Cache-Control") != "private, no-store" {
		c.t.Fatalf("%s %s as %s returned %d, expected %d", method, path, c.who, w.Code, want)
	}
	return w.Body.Bytes()
}
func (c *client) history() []details {
	var entries []details
	if json.Unmarshal(c.send("GET", "items", nil, 200), &entries) != nil {
		c.t.Fatal("invalid history")
	}
	return entries
}
func testGallery(t *testing.T) (*client, *gallery, *time.Time) {
	now := time.Now().UTC()
	g := &gallery{items: make(map[string]photo), busy: make(chan struct{}, 1), now: func() time.Time { return now }}
	c := &client{t, http.NewServeMux(), "alice", host, "image/png"}
	g.routes(c.mux, host, func(r *http.Request) (string, string, string) { return c.who, "", "owner" })
	t.Cleanup(func() {
		g.mu.Lock()
		defer g.mu.Unlock()
		for k := range g.items {
			g.remove(k)
		}
	})
	return c, g, &now
}
func sample(t *testing.T, w int) []byte {
	var b bytes.Buffer
	if err := png.Encode(&b, image.NewRGBA(image.Rect(0, 0, w, 1))); err != nil {
		t.Fatal(err)
	}
	return b.Bytes()
}
func TestPrivateGallery(t *testing.T) {
	c, g, now := testGallery(t)
	c.who = ""
	c.send("GET", "", nil, 303)
	c.send("GET", "items", nil, 401)
	c.send("POST", "items?ttl=1h", sample(t, 5), 401)
	c.who = "alice"
	c.send("GET", "", nil, 200)
	c.origin = "https://other.test"
	c.send("POST", "items?ttl=1h", sample(t, 5), 403)
	c.origin = host
	c.send("POST", "items?ttl=1h", append(sample(t, 5), []byte("hidden marker")...), 201)
	entries := c.history()
	if len(entries) != 1 || entries[0].Expires.Sub(*now) != time.Hour {
		t.Fatal("history or expiry")
	}
	path := "items/" + entries[0].Key
	if bytes.Contains(c.send("GET", path, nil, 200), []byte("hidden marker")) {
		t.Fatal("trailer retained")
	}
	c.who = "bob"
	if len(c.history()) != 0 {
		t.Fatal("gallery shared")
	}
	c.send("GET", path, nil, 404)
	c.send("DELETE", path, nil, 404)
	c.who = "alice"
	c.origin = ""
	c.send("DELETE", path, nil, 403)
	c.origin = host
	c.send("DELETE", path, nil, 204)
	c.send("GET", path, nil, 404)
	if g.used != 0 {
		t.Fatal("space not released")
	}
	c.send("POST", "items?ttl=15m", sample(t, 1), 201)
	path = "items/" + c.history()[0].Key
	*now = now.Add(15 * time.Minute)
	c.send("GET", path, nil, 404)
	if len(c.history()) != 0 || g.used != 0 {
		t.Fatal("expired gallery entry")
	}
}
func TestUploadLimits(t *testing.T) {
	c, g, _ := testGallery(t)
	c.send("POST", "items?ttl=30d", sample(t, 2), 400)
	c.send("POST", "items?ttl=1h", make([]byte, maxFile+1), 413)
	c.send("POST", "items?ttl=1h", sample(t, 4097), 422)
	c.send("POST", "items?ttl=1h", []byte("bad image"), 422)
	c.kind = "image/svg+xml"
	c.send("POST", "items?ttl=1h", sample(t, 2), 415)
	c.kind = "image/jpeg"
	c.send("POST", "items?ttl=1h", sample(t, 2), 422)
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, image.NewRGBA(image.Rect(0, 0, 5, 5)), nil); err != nil {
		t.Fatal(err)
	}
	g.busy <- struct{}{}
	c.send("POST", "items?ttl=1h", encoded.Bytes(), 429)
	<-g.busy
	for range perMember {
		c.send("POST", "items?ttl=24h", encoded.Bytes(), 201)
	}
	c.send("POST", "items?ttl=1h", encoded.Bytes(), 409)
	if len(c.history()) != perMember {
		t.Fatal("incorrect per-member limit")
	}
}

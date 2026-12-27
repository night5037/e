package community

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateInbox(t *testing.T) {
	c := Config{Origin: "https://site.test", InboxPath: filepath.Join(t.TempDir(), "queue.json")}
	data := `{"Topic":"Game","Story":"A fan shared an early character sketch.","Year":2022,"Source":"https://www.reddit.com/r/YourRAGE/comments/ydg0q7"}`
	run := func(method, body, role string, code int) string {
		m := http.NewServeMux()
		inbox(m, c, func(*http.Request) (string, string, string) { return "", "", role })
		r := httptest.NewRequest(method, c.Origin+"/api/v1/lore-inbox", strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		r.Header.Set("Origin", c.Origin)
		w := httptest.NewRecorder()
		m.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatalf("%s: %d", method, w.Code)
		}
		return w.Body.String()
	}
	run("POST", strings.Replace(data, "www.reddit.com", "reddit.com.example.org", 1), "", 400)
	run("POST", data, "", 202)
	run("POST", data, "", 202)
	run("GET", "", "", 403)
	run("DELETE", data, "viewer", 403)
	if strings.Count(run("GET", "", "owner", 200), "sketch") != 1 {
		t.Fatal("lost or duplicated")
	}
	run("DELETE", data, "owner", 202)
	if strings.Contains(run("GET", "", "owner", 200), "sketch") {
		t.Fatal("removal failed")
	}
}

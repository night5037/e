package community

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
)

func TestPrivateInbox(t *testing.T) {
	c := Config{Origin: "https://site.test", Inbox: NewLoreInbox(filepath.Join(t.TempDir(), "queue.json"))}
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
	if got := c.Inbox.SubmitChat("2022 Game | A fan shared an early character sketch. | https://www.reddit.com/r/YourRAGE/comments/ydg0q7"); !strings.Contains(got, "submitted") {
		t.Fatal(got)
	}
	if got := c.Inbox.SubmitChat("2023 A new sketch appeared on stream. https://youtu.be/example"); !strings.Contains(got, "submitted") {
		t.Fatal(got)
	}
	if !strings.Contains(run("GET", "", "owner", 200), "new sketch") {
		t.Fatal("chat story missing in website queue")
	}
	run("GET", "", "", 403)
	run("DELETE", data, "viewer", 403)
	if strings.Count(run("GET", "", "owner", 200), "early character sketch") != 1 {
		t.Fatal("lost or duplicated")
	}
	run("DELETE", data, "owner", 202)
	if strings.Contains(run("GET", "", "owner", 200), "early character sketch") {
		t.Fatal("removal failed")
	}
}

func TestChatInbox(t *testing.T) {
	path := filepath.Join(t.TempDir(), "inbox.json")
	b := NewLoreInbox(path)
	const link = "https://youtu.be/example?t=90"
	const story = "A fan shared the sketch live"
	for _, bad := range []string{"2016 " + story + " " + link, "2021 " + story, "2021 too short " + link, "2021 " + story + " https://youtube.com.fake.example/video", "2021 " + story + " @someone " + link, "2021 " + story + " " + link + " " + link} {
		if got := b.SubmitChat(bad); strings.Contains(got, "submitted") {
			t.Fatal(bad, got)
		}
	}
	for _, text := range []string{"2022 Fan game | " + story + " | " + link, "2022 | Fan game | " + story + " | " + link, "2023 " + story + " " + link} {
		if got := b.SubmitChat(text); !strings.Contains(got, "submitted for review") || strings.Contains(got, story) {
			t.Fatal(got)
		}
	}
	rows, status := NewLoreInbox(path).apply("GET", suggestion{})
	if status != 200 || len(rows) != 2 || rows[0].Topic != "Fan game" || rows[0].Source != link || rows[0].Story != story || rows[1].Year != 2023 || rows[1].Story != story {
		t.Fatal(rows)
	}
	for i := 0; i < 12; i++ {
		if _, status := b.apply("POST", rows[0]); status != 202 {
			t.Fatal(status)
		}
	}
	if got := b.SubmitChat("2023 " + story + " " + link); !strings.Contains(got, "minute") {
		t.Fatal(got)
	}
}

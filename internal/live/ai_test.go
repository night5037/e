package live

import (
	"encoding/json"
	"fmt"
	"github.com/night5037/e/internal/aiworker"
	"github.com/night5037/e/internal/command"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestGPTWorker(t *testing.T) {
	t.Setenv("RAGEGPT_OPENAI_ENABLED", "false")
	key := strings.Repeat("k", 40)
	t.Setenv("RAGEGPT_AI_WORKER_TOKEN", key)
	c := &Chat{channel: "42"}
	handler := c.handlers()["gpt"]
	ask := func(q string) string {
		r, err := command.LiveParse(command.Input{ID: "parent", UserID: "42", Login: "tester", Text: "?gpt " + q})
		if err != nil {
			t.Fatal(err)
		}
		r.SubjectID = "42"
		got, e := handler(t.Context(), r)
		if e != nil {
			t.Fatal(e)
		}
		return got
	}
	const q = "Why is the sky blue?"
	if got := ask(q); got != aiworker.Offline {
		t.Fatal(got)
	}
	call := func(method, body, token string) *httptest.ResponseRecorder {
		r := httptest.NewRequest(method, "/api/v1/ai-worker", strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		aiworker.Default.ServeHTTP(w, r)
		return w
	}
	if call("GET", "", "wrong").Code != 404 {
		t.Fatal("unauthenticated worker")
	}
	for _, answer := range []string{"Air scatters blue light.", "https://example.com"} {
		done := make(chan string, 1)
		go func() {
			w := call("GET", "", key)
			var j map[string]string
			if json.Unmarshal(w.Body.Bytes(), &j) != nil || len(j) != 2 || j["question"] != q || j["id"] == "" {
				done <- "bad payload"
				return
			}
			if call("POST", `{"id":"wrong","answer":"oops"}`, key).Code != 409 {
				done <- "stale"
				return
			}
			body := fmt.Sprintf(`{"id":%q,"answer":%q}`, j["id"], answer)
			if call("POST", body, key).Code != 204 || call("POST", body, key).Code != 409 {
				done <- "duplicate"
				return
			}
			done <- ""
		}()
		deadline := time.Now().Add(2 * time.Second)
		for aiworker.Default.Status() != "Ready" {
			if time.Now().After(deadline) {
				t.Fatal("worker unavailable")
			}
			time.Sleep(time.Millisecond)
		}
		if got := ask("what is afk"); !strings.Contains(got, "away from keyboard") {
			t.Fatal(got)
		}
		if got := ask("my password is private"); !strings.Contains(got, "public text") {
			t.Fatal(got)
		}
		got := ask(q)
		if err := <-done; err != "" {
			t.Fatal(err)
		}
		if answer[0] == 'A' && got != "AI • "+answer || answer[0] == 'h' && !strings.Contains(got, "safe reply") {
			t.Fatal(got)
		}
	}
}

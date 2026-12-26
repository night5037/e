package main

import (
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestReviewAndLimits(t *testing.T) {
	var q reviewQueue
	now := time.Now()
	for i := 0; i < 20; i++ {
		if !q.admit(now, false) {
			t.Fatal("too early")
		}
	}
	if q.admit(now, false) || !q.admit(now, true) || !q.admit(now.Add(time.Minute), false) {
		t.Fatal("limiter")
	}
	s := &service{dir: t.TempDir(), token: "owner"}
	h := s.routes()
	id := secret(16)
	path := filepath.Join(s.dir, id+".v2")
	if err := os.WriteFile(path, []byte("test"), 0600); err != nil {
		t.Fatal(err)
	}
	run := func(method, url, token string, code int) string {
		t.Helper()
		r := httptest.NewRequest(method, origin+url, strings.NewReader(`"privacy"`))
		r.Header.Set("X-RageGPT-Report", "1")
		r.Header.Set("Authorization", "Bearer "+token)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != code {
			t.Fatal(url, w.Code)
		}
		return w.Body.String()
	}
	run("POST", "/report/"+id, "", 202)
	run("DELETE", "/review/"+id, "guest", 401)
	if !strings.Contains(run("GET", "/review", "owner", 200), id) {
		t.Fatal("missing")
	}
	run("POST", "/review/"+id, "owner", 204)
	run("DELETE", "/review/"+id, "owner", 404)
	run("POST", "/report/"+id, "", 202)
	run("DELETE", "/review/"+id, "owner", 204)
	if _, err := os.Stat(path); !os.IsNotExist(err) {
		t.Fatal("not removed")
	}
}

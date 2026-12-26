package main

import (
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestPastes(t *testing.T) {
	s := &service{token: "local"}
	h := s.routes()
	request := func(method, path, key, expiry, body string, want int) *httptest.ResponseRecorder {
		t.Helper()
		r := httptest.NewRequest(method, path, strings.NewReader(body))
		r.Header.Set("Authorization", "Bearer "+key)
		r.Header.Set("X-Expiry", expiry)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatal(method, w.Code)
		}
		return w
	}
	p := origin + "/pastes"
	request("POST", p, "", "10m", "x", 401)
	request("POST", p, "local", "forever", "x", 400)
	request("POST", p, "local", "10m", strings.Repeat("x", 32769), 400)
	text := "<script>alert(1)</script>"
	w := request("POST", p, "local", "10m", text, 201)
	var data map[string]string
	if json.Unmarshal(w.Body.Bytes(), &data) != nil || data["expires"] == "" {
		t.Fatal("no expiry")
	}
	url := data["url"]
	w = request("GET", url, "", "", "", 200)
	if w.Body.String() != text || w.Header().Get("Content-Type") != "text/plain; charset=utf-8" {
		t.Fatal("unexpected rendering")
	}
	request("DELETE", url, "", "", "", 401)
	request("DELETE", url, "local", "", "", 204)
	request("GET", url, "", "", "", 404)
}

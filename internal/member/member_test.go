package member

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func fixture() *store { return &store{members: map[string]*profile{}} }
func TestGuard(t *testing.T) {
	mux := http.NewServeMux()
	const origin = "https://site.example"
	Register(mux, origin, func(r *http.Request) (string, string, string) {
		return r.Header.Get("Actor"), r.Header.Get("Actor"), "viewer"
	})
	for _, test := range []struct {
		actor, host, header string
		want                int
	}{{"", origin, "", 401}, {"lee", "https://other.example", "lee", 403}, {"lee", origin, "guest", 403}, {"lee", origin, "lee", 200}} {
		r := httptest.NewRequest("POST", origin+"/member/data", strings.NewReader(`{"Action":"save","Value":"yrg"}`))
		r.Header.Set("Actor", test.actor)
		r.Header.Set("X-Member", test.header)
		r.Header.Set("Origin", test.host)
		r.Header.Set("Content-Type", "application/json")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, r)
		if w.Code != test.want {
			t.Fatal(w.Code, test)
		}
	}
}
func TestPrivacy(t *testing.T) {
	s := fixture()
	now := time.Now()
	size := func(want int) {
		raw, _ := s.process("b", "second", change{}, now)
		var out struct {
			Board []struct {
				Login string
				Count int
			}
			Saved map[string]time.Time
		}
		if json.Unmarshal(raw, &out) != nil || len(out.Board) != want || len(out.Saved) != 0 || (want == 1 && (out.Board[0].Login != "first" || out.Board[0].Count != 1)) {
			t.Fatal(string(raw))
		}
	}
	act := func(a string) {
		if _, status := s.process("a", "first", change{Action: a, Value: "yrg"}, now); status != 200 {
			t.Fatal(a)
		}
	}
	act("save")
	act("save")
	size(0)
	act("list")
	size(1)
	act("hide")
	size(0)
	act("list")
	act("erase")
	size(0)
	act("save")
	act("list")
	now = now.Add(24 * time.Hour)
	size(0)
	if len(s.members) > 0 {
		t.Fatal("not expired")
	}
}

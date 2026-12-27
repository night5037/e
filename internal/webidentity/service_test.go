package webidentity

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

const site = "https://rage.example"

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func request(mux *http.ServeMux, method, path, origin string, cookies ...*http.Cookie) *httptest.ResponseRecorder {
	r := httptest.NewRequest(method, site+path, nil)
	r.Header.Set("Origin", origin)
	for _, c := range cookies {
		r.AddCookie(c)
	}
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, r)
	return w
}
func TestLogin(t *testing.T) {
	for _, test := range []struct{ owner, client, role string }{{"42", "app", "owner"}, {"99", "app", "viewer"}, {"", "app", "viewer"}, {"42", "another", ""}} {
		s := New(site, "app", test.owner)
		mux := http.NewServeMux()
		s.Register(mux)
		if request(mux, "POST", "/auth/login", "https://other.example").Code != 403 {
			t.Fatal("foreign login")
		}
		start := request(mux, "POST", "/auth/login", site)
		if start.Code != 200 {
			t.Fatal(start.Code)
		}
		f := start.Result().Cookies()[0]
		if !f.HttpOnly || !f.Secure || f.Path != "/" || f.SameSite != http.SameSiteLaxMode {
			t.Fatal("unsafe cookie")
		}
		var payload map[string]string
		if err := json.Unmarshal(start.Body.Bytes(), &payload); err != nil {
			t.Fatal(err)
		}
		u, err := url.Parse(payload["url"])
		if err != nil || u.Host != "id.twitch.tv" {
			t.Fatal("wrong provider")
		}
		q := u.Query()
		if q.Get("scope") != "" || q.Get("state") == "" || q.Get("redirect_uri") != site+"/auth/callback" || q.Get("code_challenge_method") != "S256" {
			t.Fatal("invalid start")
		}
		path := "/auth/callback?code=abc&state=" + q.Get("state")
		if request(mux, "GET", path, "").Code != 400 || request(mux, "GET", path+"x", "", f).Code != 400 {
			t.Fatal("invalid browser binding")
		}
		calls := 0
		s.client.Transport = transport(func(r *http.Request) (*http.Response, error) {
			calls++
			var body string
			switch r.URL.String() {
			case endpoint + "/token":
				if r.Method != "POST" || r.ParseForm() != nil || r.Form.Get("code") != "abc" || r.Form.Has("client_secret") {
					t.Fatal("exchange")
				}
				digest := sha256.Sum256([]byte(r.Form.Get("code_verifier")))
				if base64.RawURLEncoding.EncodeToString(digest[:]) != q.Get("code_challenge") {
					t.Fatal("PKCE mismatch")
				}
				body = `{"access_token":"temporary"}`
			case endpoint + "/validate":
				if r.Header.Get("Authorization") != "Bearer temporary" {
					t.Fatal("validation")
				}
				body = `{"user_id":"42","login":"viewer","client_id":"` + test.client + `","expires_in":3600}`
			default:
				t.Fatal("unexpected network request")
			}
			return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
		})
		cb := request(mux, "GET", path, "", f)
		if cb.Code != 303 || calls != 2 || request(mux, "GET", path, "", f).Code != 400 {
			t.Fatal("callback replay")
		}
		if test.role == "" {
			if cb.Header().Get("Location") != "/?signin=failed" || len(s.sessions) != 0 {
				t.Fatal("wrong client accepted")
			}
			continue
		}
		if cb.Header().Get("Location") != "/" || len(cb.Result().Cookies()) != 2 {
			t.Fatal("login failed")
		}
		cookie := cb.Result().Cookies()[1]
		status := func() string { return request(mux, "GET", "/auth/session", "", cookie).Body.String() }
		if !strings.Contains(status(), `"role":"`+test.role+`"`) || strings.Contains(status(), "temporary") {
			t.Fatal(status())
		}
		if request(mux, "POST", "/auth/logout", "", cookie).Code != 403 || request(mux, "POST", "/auth/logout", site, cookie).Code != 204 || strings.Contains(status(), "viewer") {
			t.Fatal("logout")
		}
	}
}
func TestDisabledAndExpired(t *testing.T) {
	for _, origin := range []string{"", "http://rage.example", site + "/extra", site + "?q=1", "https://other@rage.example"} {
		s := New(origin, "app", "42")
		mux := http.NewServeMux()
		s.Register(mux)
		if request(mux, "POST", "/auth/login", site).Code != 503 {
			t.Fatal("misconfigured origin enabled")
		}
	}
	s := New(site, "app", "42")
	s.sessions["old"] = session{"42", "old", time.Now().Add(-time.Hour)}
	r := httptest.NewRequest("GET", site+"/", nil)
	r.AddCookie(&http.Cookie{Name: sessionCookie, Value: "old"})
	if id, _, _ := s.User(r); id != "" {
		t.Fatal("expired user")
	}
}

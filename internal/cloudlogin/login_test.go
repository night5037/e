package cloudlogin

import (
	"crypto/sha256"
	"encoding/base64"
	"html"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/night5037/e/internal/twitchauth"
)

const origin = "https://example.com"
const secret = "01234567890123456789012345678901"

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func TestDisabled(t *testing.T) {
	s, err := twitchauth.New("app", "1621990854", "unused", make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		host, key, id string
		session       *twitchauth.Session
	}{
		{origin, "short", "app", s}, {"http://example.com", secret, "app", s}, {origin + "/", secret, "app", s}, {origin, secret, "other", s}, {origin, secret, "app", nil},
	} {
		mux := http.NewServeMux()
		Register(mux, c.host, c.key, c.id, c.session, nil)
		for _, path := range []string{"/bot/connect", "/bot/callback"} {
			w := httptest.NewRecorder()
			mux.ServeHTTP(w, httptest.NewRequest("GET", origin+path, nil))
			if w.Code != 404 {
				t.Fatal("disabled endpoint visible")
			}
		}
	}
}

func TestLogin(t *testing.T) {
	for _, bot := range []string{"1621990854", "1"} {
		t.Run(bot, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "vault")
			s, err := twitchauth.New("app", "1621990854", path, make([]byte, 32))
			if err != nil {
				t.Fatal(err)
			}
			mux := http.NewServeMux()
			successes := 0
			Register(mux, origin, secret, "app", s, func() { successes++ })
			request := func(method, target, from, key string, cookie *http.Cookie, want int) *httptest.ResponseRecorder {
				r := httptest.NewRequest(method, target, strings.NewReader("secret="+key+"&ready=yes"))
				r.Header.Set("Origin", from)
				r.Header.Set("Content-Type", "application/x-www-form-urlencoded")
				if cookie != nil {
					r.AddCookie(cookie)
				}
				w := httptest.NewRecorder()
				mux.ServeHTTP(w, r)
				if w.Code != want || w.Header().Get("Cache-Control") != "no-store" || strings.Contains(w.Body.String(), secret) || strings.Contains(w.Body.String(), "fake-access") {
					t.Fatalf("%s %d: %s", method, w.Code, w.Body.String())
				}
				return w
			}
			start := origin + "/bot/connect"
			request("GET", start, "", "", nil, 200)
			request("POST", "https://other.example/bot/connect", origin, secret, nil, 404)
			request("POST", start, "https://other.example", secret, nil, 400)
			request("POST", start, origin, "wrong", nil, 403)
			request("POST", start, origin, strings.Repeat("x", 1024), nil, 400)
			w := request("POST", start, origin, secret, nil, 200)
			c := w.Result().Cookies()[0]
			if !c.HttpOnly || !c.Secure || c.Path != "/" || c.SameSite != http.SameSiteLaxMode || c.MaxAge != 300 {
				t.Fatal("unsafe cookie")
			}
			link := regexp.MustCompile(`href="([^"]+)"`).FindStringSubmatch(w.Body.String())
			if len(link) != 2 {
				t.Fatal("missing consent link")
			}
			u, err := url.Parse(html.UnescapeString(link[1]))
			if err != nil {
				t.Fatal(err)
			}
			q := u.Query()
			callback := origin + "/bot/callback"
			if u.Scheme != "https" || u.Host != "id.twitch.tv" || q.Get("redirect_uri") != callback || q.Get("scope") != "user:read:chat user:write:chat" || q.Get("code_challenge_method") != "S256" || q.Get("state") == "" || q.Get("state") == c.Value {
				t.Fatal("bad consent request")
			}
			exchanges, revocations := 0, 0
			old := http.DefaultTransport
			defer func() { http.DefaultTransport = old }()
			http.DefaultTransport = transport(func(r *http.Request) (*http.Response, error) {
				var body string
				switch r.URL.Host + r.URL.Path {
				case "id.twitch.tv/oauth2/token":
					exchanges++
					sum := sha256.Sum256([]byte(r.PostFormValue("code_verifier")))
					if base64.RawURLEncoding.EncodeToString(sum[:]) != q.Get("code_challenge") || r.PostFormValue("redirect_uri") != callback || r.PostFormValue("code") != "fake-code" || r.PostFormValue("client_id") != "app" {
						t.Fatal("bad exchange")
					}
					body = `{"access_token":"fake-access","refresh_token":"fake-refresh"}`
				case "id.twitch.tv/oauth2/validate":
					body = `{"client_id":"app","user_id":"` + bot + `","login":"ragegpt","scopes":["user:read:chat","user:write:chat"],"expires_in":3600}`
				case "api.twitch.tv/helix/users":
					body = `{"data":[{"id":"36926489","login":"yourragegaming"}]}`
				case "id.twitch.tv/oauth2/revoke":
					revocations++
				default:
					t.Fatal("unexpected destination")
				}
				return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}, nil
			})
			target := callback + "?code=fake-code&state=" + q.Get("state")
			request("GET", target, "", "", nil, 400)
			request("GET", target+"X", "", "", c, 400)
			request("GET", target+"&code=other", "", "", c, 400)
			wrong := *c
			wrong.Value = "other"
			request("GET", target, "", "", &wrong, 400)
			if bot == "1" {
				request("GET", target, "", "", c, 502)
				if _, err := os.Stat(path); !os.IsNotExist(err) || successes != 0 || revocations != 1 {
					t.Fatal("wrong identity retained")
				}
			} else {
				request("GET", target, "", "", c, 200)
				if _, err := s.Check(t.Context()); err != nil || successes != 1 || revocations != 0 {
					t.Fatal("missing authorization", err)
				}
			}
			request("GET", target, "", "", c, 400)
			if exchanges != 1 {
				t.Fatal("exchange repeated")
			}
		})
	}
}

func TestConnectFormOrigin(t *testing.T) {
	s, err := twitchauth.New("app", "1621990854", t.TempDir()+"/unused", make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	mux := http.NewServeMux()
	Register(mux, origin, secret, "app", s, nil)
	w := httptest.NewRecorder()
	mux.ServeHTTP(w, httptest.NewRequest("GET", origin+"/bot/connect", nil))
	if w.Code != 200 || w.Header().Get("Referrer-Policy") != "same-origin" {
		t.Fatal("browser cannot submit operator form")
	}
	for _, from := range []string{"null", "https://other.example", ""} {
		req := httptest.NewRequest("POST", origin+"/bot/connect", strings.NewReader("ready=yes&secret="+secret))
		req.Header.Set("Origin", from)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		w := httptest.NewRecorder()
		mux.ServeHTTP(w, req)
		if w.Code != 400 {
			t.Error("foreign form accepted", from)
		}
	}
}

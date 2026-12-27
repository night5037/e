// Package cloudlogin provides an optional single-operator Twitch login.
package cloudlogin

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"html/template"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"

	"github.com/night5037/e/internal/twitchauth"
)

const cookieName = "__Host-rage-bot-flow"
const ttl = 5 * time.Minute
const form = `<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Connect RageGPT</title>
<h1>Connect RageGPT</h1><p>Sign in to Twitch as RageGPT. This enables reading and replying in yourragegaming chat when the worker is enabled.</p>
<form method="post" action="/bot/connect" autocomplete="off">
<p><label>Operator secret <input type="password" name="secret" required minlength="32" maxlength="128" autocomplete="off"></label></p>
<p><label><input type="checkbox" name="ready" value="yes" required> I stopped any other copies of the bot.</label></p>
<button>Start sign-in</button></form></html>`

var next = template.Must(template.New("next").Parse(`<!doctype html><html lang="en"><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><title>Authorize RageGPT</title><h1>Authorize RageGPT</h1><p>Use the RageGPT account in this browser within five minutes.</p><a href="{{.}}" rel="noreferrer">Continue to Twitch</a></html>`))

type pending struct {
	state, browser string
	expires        time.Time
	flow           *twitchauth.CloudFlow
}

func cookie(value string, age int) *http.Cookie {
	return &http.Cookie{Name: cookieName, Value: value, Path: "/", HttpOnly: true, Secure: true, SameSite: http.SameSiteLaxMode, MaxAge: age}
}

// Register leaves both endpoints absent unless the entire login is configured.
// One pending login at a time bounds memory and lets the operator cancel by restarting.
func Register(mux *http.ServeMux, origin, secret, clientID string, session *twitchauth.Session, onSuccess func()) {
	if !session.CloudConfigured(origin, clientID) || !regexp.MustCompile(`^[A-Za-z0-9_-]{32,128}$`).MatchString(secret) {
		return
	}
	expected := sha256.Sum256([]byte(secret))
	var mu sync.Mutex
	var current pending
	route := func(path string, h http.HandlerFunc) {
		mux.HandleFunc(path, func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			w.Header().Set("Referrer-Policy", "no-referrer")
			w.Header().Set("Content-Security-Policy", "default-src 'none'; base-uri 'none'; frame-ancestors 'none'; form-action 'self'")
			w.Header().Set("X-Content-Type-Options", "nosniff")
			w.Header().Set("X-Robots-Tag", "noindex, nofollow")
			if "https://"+r.Host != origin || r.URL.EscapedPath() != path {
				http.NotFound(w, r)
				return
			}
			h(w, r)
		})
	}
	route("/bot/connect", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.RawQuery != "" {
			http.NotFound(w, r)
			return
		}
		if r.Method == http.MethodGet {
			// Chrome sends Origin: null on a form POST from a no-referrer page.
			w.Header().Set("Referrer-Policy", "same-origin")
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			io.WriteString(w, form)
			return
		}
		r.Body = http.MaxBytesReader(w, r.Body, 1024)
		if r.Method != http.MethodPost || len(r.Header.Values("Origin")) != 1 || r.Header.Get("Origin") != origin || r.ParseForm() != nil || len(r.PostForm["secret"]) != 1 || r.PostForm.Get("ready") != "yes" {
			http.Error(w, "Invalid request.", 400)
			return
		}
		digest := sha256.Sum256([]byte(r.PostForm.Get("secret")))
		if subtle.ConstantTimeCompare(digest[:], expected[:]) != 1 {
			http.Error(w, "Access denied.", 403)
			return
		}
		flow, state, target := session.BeginCloud(origin, clientID)
		if flow == nil {
			http.Error(w, "Sign-in unavailable.", 503)
			return
		}
		browser := rand.Text()
		mu.Lock()
		current = pending{state, browser, time.Now().Add(ttl), flow}
		mu.Unlock()
		http.SetCookie(w, cookie(browser, int(ttl/time.Second)))
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = next.Execute(w, target)
	})
	route("/bot/callback", func(w http.ResponseWriter, r *http.Request) {
		q, err := url.ParseQuery(r.URL.RawQuery)
		cookies := r.CookiesNamed(cookieName)
		if r.Method != http.MethodGet || err != nil || len(cookies) != 1 || len(q["state"]) != 1 || len(q["code"]) != 1 || strings.TrimSpace(q.Get("code")) == "" || len(q.Get("code")) > 1024 || q.Has("error") {
			http.Error(w, "Sign-in incomplete. Start again at /bot/connect.", 400)
			return
		}
		mu.Lock()
		var flow *twitchauth.CloudFlow
		if time.Now().Before(current.expires) && subtle.ConstantTimeCompare([]byte(current.browser), []byte(cookies[0].Value)) == 1 && subtle.ConstantTimeCompare([]byte(current.state), []byte(q.Get("state"))) == 1 {
			flow = current.flow
			current = pending{}
		}
		mu.Unlock()
		if flow == nil {
			http.Error(w, "Invalid or expired sign-in.", 400)
			return
		}
		http.SetCookie(w, cookie("", -1))
		ctx, cancel := context.WithTimeout(r.Context(), 18*time.Second)
		defer cancel()
		if err := flow.Accept(ctx, q.Get("code")); err != nil {
			http.Error(w, twitchauth.PublicError(err), 502)
			return
		}
		if onSuccess != nil {
			onSuccess()
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		io.WriteString(w, "RageGPT authorization saved. You can close this tab.")
	})
}

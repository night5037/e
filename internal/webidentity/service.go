// Package webidentity handles Twitch sign-in for the public website only.
// Sessions never represent a desktop operator or grant Twitch chat access.
package webidentity

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"sync"
	"time"
)

const (
	endpoint      = "https://id.twitch.tv/oauth2"
	flowCookie    = "__Host-rage-flow"
	sessionCookie = "__Host-rage-session"
	capacity      = 2048
)

var (
	validID     = regexp.MustCompile("^[1-9][0-9]{0,19}$")
	validClient = regexp.MustCompile("^[a-zA-Z0-9]{1,128}$")
	validLogin  = regexp.MustCompile("^[a-z0-9_]{1,25}$")
)

type flow struct {
	state, verifier string
	expires         time.Time
}
type session struct {
	id, login string
	expires   time.Time
}

// Service holds only transient browser sessions. Both grants and sessions
// expire before Twitch's hourly revalidation interval. Restart clears both.
type Service struct {
	origin, clientID, ownerID string
	client                    *http.Client
	mu                        sync.Mutex
	flows                     map[string]flow
	sessions                  map[string]session
}

// New requires a canonical HTTPS origin without a trailing slash. A blank
// ownerID grants every authenticated user the viewer role. Malformed
// configuration disables login. Never take ownerID from a browser.
func New(origin, clientID, ownerID string) *Service {
	s := &Service{flows: make(map[string]flow), sessions: make(map[string]session), client: &http.Client{CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	u, err := url.Parse(origin)
	if err == nil && u.Scheme == "https" && u.Hostname() != "" && origin == "https://"+u.Host && validClient.MatchString(clientID) && (ownerID == "" || validID.MatchString(ownerID)) {
		s.origin, s.clientID, s.ownerID = origin, clientID, ownerID
	}
	return s
}
func (s *Service) enabled(r *http.Request) bool {
	return s.origin != "" && "https://"+r.Host == s.origin
}
func readCookie(r *http.Request, name string) string {
	values := r.CookiesNamed(name)
	if len(values) != 1 {
		return ""
	}
	return values[0].Value
}
func cookie(w http.ResponseWriter, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{Name: name, Value: value, Path: "/", Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode, MaxAge: age})
}

// User returns empty strings for anonymous requests. Mutations must use a
// same-origin request. Authorization is based solely on Twitch's numeric ID.
func (s *Service) User(r *http.Request) (id, login, role string) {
	if !s.enabled(r) || (r.Method != "GET" && r.Method != "HEAD" && r.Header.Get("Origin") != s.origin) {
		return "", "", ""
	}
	key := readCookie(r, sessionCookie)
	s.mu.Lock()
	defer s.mu.Unlock()
	u, ok := s.sessions[key]
	if !ok || !time.Now().Before(u.expires) {
		delete(s.sessions, key)
		return "", "", ""
	}
	role = "viewer"
	if u.id == s.ownerID {
		role = "owner"
	}
	return u.id, u.login, role
}
func (s *Service) Register(mux *http.ServeMux) {
	mux.HandleFunc("/auth/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("X-Content-Type-Options", "nosniff")
		if r.Method == "GET" && r.URL.Path == "/auth/session" {
			_, login, role := s.User(r)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]any{"enabled": s.enabled(r), "login": login, "role": role})
			return
		}
		if !s.enabled(r) {
			http.Error(w, "Twitch login unavailable.", 503)
			return
		}
		if r.Method == "GET" && r.URL.Path == "/auth/callback" {
			s.callback(w, r)
			return
		}
		if r.Method != "POST" || r.Header.Get("Origin") != s.origin {
			http.Error(w, "Same-origin POST required.", 403)
			return
		}
		switch r.URL.Path {
		case "/auth/login":
			s.start(w, r)
		case "/auth/logout":
			s.mu.Lock()
			delete(s.sessions, readCookie(r, sessionCookie))
			delete(s.flows, readCookie(r, flowCookie))
			s.mu.Unlock()
			cookie(w, sessionCookie, "", -1)
			cookie(w, flowCookie, "", -1)
			w.WriteHeader(204)
		default:
			http.NotFound(w, r)
		}
	})
}
func nonce() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func (s *Service) start(w http.ResponseWriter, r *http.Request) {
	now := time.Now()
	f := flow{nonce(), nonce(), now.Add(5 * time.Minute)}
	key := nonce()
	s.mu.Lock()
	delete(s.flows, readCookie(r, flowCookie))
	for k, v := range s.flows {
		if !now.Before(v.expires) {
			delete(s.flows, k)
		}
	}
	for k, v := range s.sessions {
		if !now.Before(v.expires) {
			delete(s.sessions, k)
		}
	}
	if len(s.flows) >= capacity || len(s.sessions) >= capacity {
		s.mu.Unlock()
		http.Error(w, "Please retry later.", 429)
		return
	}
	s.flows[key] = f
	s.mu.Unlock()
	challenge := sha256.Sum256([]byte(f.verifier))
	q := url.Values{
		"client_id": {s.clientID}, "redirect_uri": {s.origin + "/auth/callback"},
		"response_type": {"code"}, "scope": {""}, "state": {f.state},
		"code_challenge_method": {"S256"}, "code_challenge": {base64.RawURLEncoding.EncodeToString(challenge[:])},
	}
	cookie(w, flowCookie, key, 300)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"url": endpoint + "/authorize?" + q.Encode()})
}

func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	key := readCookie(r, flowCookie)
	q, err := url.ParseQuery(r.URL.RawQuery)
	s.mu.Lock()
	f, found := s.flows[key]
	ok := found && time.Now().Before(f.expires) && err == nil && len(q["state"]) == 1 && q.Get("state") == f.state
	if ok {
		delete(s.flows, key)
	}
	s.mu.Unlock()
	if !ok {
		http.Error(w, "Invalid or expired login. Return home and try again.", 400)
		return
	}
	cookie(w, flowCookie, "", -1)
	if q.Has("error") || len(q["code"]) != 1 || q.Get("code") == "" || len(q.Get("code")) > 1024 {
		http.Redirect(w, r, "/?signin=cancelled", 303)
		return
	}
	ctx, cancel := context.WithTimeout(r.Context(), 4*time.Second)
	defer cancel()
	u, ok := s.exchange(ctx, q.Get("code"), f.verifier)
	if !ok {
		http.Redirect(w, r, "/?signin=failed", 303)
		return
	}
	token := nonce()
	s.mu.Lock()
	delete(s.sessions, readCookie(r, sessionCookie))
	if len(s.sessions) >= capacity {
		s.mu.Unlock()
		http.Error(w, "Please retry later.", 429)
		return
	}
	s.sessions[token] = u
	s.mu.Unlock()
	cookie(w, sessionCookie, token, 1800)
	http.Redirect(w, r, "/", 303)
}

func (s *Service) request(req *http.Request, v any) bool {
	res, err := s.client.Do(req)
	if err != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return false
	}
	const limit = 32 << 10
	raw, err := io.ReadAll(io.LimitReader(res.Body, limit+1))
	return err == nil && len(raw) <= limit && json.Unmarshal(raw, v) == nil
}

// Discard the OAuth token after checking it directly with Twitch. Never
// expose it in a URL, browser response, error or persistent store.
func (s *Service) exchange(ctx context.Context, code, verifier string) (session, bool) {
	form := url.Values{"client_id": {s.clientID}, "code": {code}, "code_verifier": {verifier}, "grant_type": {"authorization_code"}, "redirect_uri": {s.origin + "/auth/callback"}}
	req, _ := http.NewRequestWithContext(ctx, "POST", endpoint+"/token", strings.NewReader(form.Encode()))
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	var token struct {
		Access string `json:"access_token"`
	}
	if !s.request(req, &token) || token.Access == "" {
		return session{}, false
	}
	req, _ = http.NewRequestWithContext(ctx, "GET", endpoint+"/validate", nil)
	req.Header.Set("Authorization", "Bearer "+token.Access)
	var v struct {
		Client  string `json:"client_id"`
		ID      string `json:"user_id"`
		Login   string `json:"login"`
		Seconds int    `json:"expires_in"`
	}
	start := time.Now()
	if !s.request(req, &v) || v.Client != s.clientID || !validID.MatchString(v.ID) || !validLogin.MatchString(v.Login) || v.Seconds <= 0 {
		return session{}, false
	}
	return session{v.ID, v.Login, start.Add(time.Duration(min(1800, v.Seconds)) * time.Second)}, true
}

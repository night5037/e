package twitchauth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const identity = `{"client_id":"app","user_id":"123","login":"ragegpt","scopes":["user:read:chat","user:write:chat"],"expires_in":7200}`
const channel = `{"data":[{"id":"36926489","login":"yourragegaming"}]}`

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func mockSession(t *testing.T, handler http.HandlerFunc) *Session {
	t.Helper()
	s, err := New("app", "123", filepath.Join(t.TempDir(), "credentials"), make([]byte, 32))
	if err != nil {
		t.Fatal(err)
	}
	s.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		w := httptest.NewRecorder()
		if r.Method == "POST" {
			if r.FormValue("client_id") != "app" || r.Form.Has("client_secret") || r.URL.RawQuery != "" {
				t.Error("unexpected form")
			}
		}
		handler(w, r)
		return w.Result(), nil
	})
	return s
}

func TestExchangeCheckRevoke(t *testing.T) {
	revoked := false
	s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.String() {
		case issuer + "token":
			if r.FormValue("grant_type") != "authorization_code" || r.FormValue("code") != "test+" || r.FormValue("code_verifier") != "verifier" || r.FormValue("redirect_uri") != Redirect {
				t.Error("wrong code exchange")
			}
			io.WriteString(w, `{"access_token":"access","refresh_token":"next"}`)
		case issuer + "validate":
			if r.Header.Get("Authorization") != "Bearer access" {
				t.Error("wrong token")
			}
			io.WriteString(w, identity)
		case users:
			if r.Header.Get("Client-Id") != "app" || r.Header.Get("Authorization") != "Bearer access" {
				t.Error("wrong Helix headers")
			}
			io.WriteString(w, channel)
		case issuer + "revoke":
			revoked = r.FormValue("token") == "access"
		default:
			t.Error("unexpected endpoint")
		}
	})
	if err := s.accept(t.Context(), "test+", "verifier"); err != nil {
		t.Fatal(err)
	}
	delay, err := s.Check(t.Context())
	if err != nil || delay != time.Hour {
		t.Fatal(delay, err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	if err := s.Watch(ctx, cancel); !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	if err := s.Disconnect(t.Context()); err != nil || !revoked {
		t.Fatal("revocation failed", err)
	}
	if _, err := s.Check(t.Context()); err != ErrLogin {
		t.Fatal(err)
	}
}

func TestIdentityMismatch(t *testing.T) {
	for _, tc := range []struct {
		from, to string
		want     error
	}{
		{"app", "other", ErrIdentity}, {"123", "456", ErrIdentity}, {"ragegpt", "wrong", ErrIdentity}, {"user:write:chat", "other", ErrIdentity},
		{"36926489", "999", ErrChannel}, {"yourragegaming", "other", ErrChannel},
	} {
		t.Run(tc.from, func(t *testing.T) {
			revoked := false
			s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.String() {
				case issuer + "token":
					io.WriteString(w, `{"access_token":"access","refresh_token":"next"}`)
				case issuer + "validate":
					io.WriteString(w, strings.ReplaceAll(identity, tc.from, tc.to))
				case users:
					io.WriteString(w, strings.ReplaceAll(channel, tc.from, tc.to))
				case issuer + "revoke":
					revoked = true
				}
			})
			if err := s.accept(t.Context(), "x", "v"); !errors.Is(err, tc.want) || !revoked {
				t.Fatal("identity accepted", err)
			}
			if _, err := s.vault.Load(); !errors.Is(err, os.ErrNotExist) {
				t.Fatal("unverified pair saved")
			}
		})
	}
}

func TestSerializedRotation(t *testing.T) {
	exchanges := 0
	s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.String() {
		case issuer + "validate":
			if r.Header.Get("Authorization") == "Bearer old" {
				w.WriteHeader(401)
				return
			}
			io.WriteString(w, identity)
		case users:
			io.WriteString(w, channel)
		case issuer + "token":
			exchanges++
			if r.FormValue("grant_type") != "refresh_token" || r.FormValue("refresh_token") != "a+b%&=" {
				t.Error("incorrect refresh encoding")
			}
			io.WriteString(w, `{"access_token":"new","refresh_token":"rotated"}`)
		}
	})
	if err := s.vault.Save(Pair{"old", "a+b%&="}); err != nil {
		t.Fatal(err)
	}
	results := make(chan error, 12)
	for range cap(results) {
		go func() { _, err := s.Check(t.Context()); results <- err }()
	}
	for range cap(results) {
		if err := <-results; err != nil {
			t.Error(err)
		}
	}
	p, err := s.vault.Load()
	if err != nil || exchanges != 1 || p != (Pair{"new", "rotated"}) {
		t.Fatal("rotation failed", err)
	}
}

func TestRefreshFailures(t *testing.T) {
	for _, status := range []int{400, 401, 429, 503, 302, 200} {
		t.Run(fmt.Sprint(status), func(t *testing.T) {
			s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
				switch r.URL.String() {
				case issuer + "validate":
					w.WriteHeader(401)
				case issuer + "token":
					w.Header().Set("Location", "https://example.org/")
					w.WriteHeader(status)
					io.WriteString(w, "private response")
				case issuer + "revoke":
					w.WriteHeader(503)
				default:
					t.Error("redirect followed")
				}
			})
			if err := s.vault.Save(Pair{"old", "secret"}); err != nil {
				t.Fatal(err)
			}
			_, err := s.Check(t.Context())
			_, saved := s.load()
			if status == 400 || status == 401 {
				if err != ErrLogin || saved != ErrLogin {
					t.Fatal("invalid grant retained", err)
				}
			} else if err != ErrService || saved != nil {
				t.Fatal("transient failure", err)
			}
			if err := s.Disconnect(t.Context()); saved == nil && err != ErrRevoke {
				t.Fatal("unconfirmed revoke", err)
			}
			if _, err := s.load(); err != ErrLogin {
				t.Fatal("local disconnect failed")
			}
		})
	}
}

func TestChatCredentials(t *testing.T) {
	s := mockSession(t, func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.String() {
		case issuer + "validate":
			io.WriteString(w, identity)
		case users:
			io.WriteString(w, channel)
		default:
			t.Error("unexpected endpoint")
		}
	})
	if err := s.vault.Save(Pair{"verified", "not-for-eventsub"}); err != nil {
		t.Fatal(err)
	}
	if _, token, _, err := s.ChatCredentials(t.Context(), "456"); err != ErrIdentity || token != "" {
		t.Fatal("wrong account accepted")
	}
	client, token, ttl, err := s.ChatCredentials(t.Context(), "123")
	if err != nil || client != "app" || token != "verified" || ttl > time.Hour || ttl <= 0 {
		t.Fatal("missing validated credentials", err)
	}
}

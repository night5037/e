package twitchauth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"io"
	"net"
	"net/http"
	"net/url"
	"strings"
	"sync/atomic"
	"time"

	"github.com/night5037/e/internal/diagnostics"
)

// Redirect must match the public client's registered Twitch redirect exactly.
const Redirect = "http://localhost:37990/callback"

func loginNonce() string {
	var b [32]byte
	rand.Read(b[:])
	return base64.RawURLEncoding.EncodeToString(b[:])
}

func authorizeURL(clientID, state, verifier string) string {
	digest := sha256.Sum256([]byte(verifier))
	q := url.Values{
		"response_type":         {"code"},
		"client_id":             {clientID},
		"redirect_uri":          {Redirect},
		"scope":                 {"user:read:chat user:write:chat"},
		"force_verify":          {"true"},
		"state":                 {state},
		"code_challenge_method": {"S256"},
		"code_challenge":        {base64.RawURLEncoding.EncodeToString(digest[:])},
	}
	return "https://id.twitch.tv/oauth2/authorize?" + q.Encode()
}

// The first valid callback consumes this login. Invalid requests cannot cancel it.
func loginHandler(state string, result chan<- string) http.Handler {
	var used atomic.Bool
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		w.Header().Set("Referrer-Policy", "no-referrer")
		w.Header().Set("Content-Security-Policy", "default-src 'none'; frame-ancestors 'none'")
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		if r.Method != http.MethodGet || r.Host != "localhost:37990" || r.URL.EscapedPath() != "/callback" || r.URL.IsAbs() {
			http.NotFound(w, r)
			return
		}
		q, err := url.ParseQuery(r.URL.RawQuery)
		if err != nil || len(q["state"]) != 1 || subtle.ConstantTimeCompare([]byte(q.Get("state")), []byte(state)) != 1 {
			http.Error(w, "Invalid login request.", http.StatusBadRequest)
			return
		}
		code := q.Get("code")
		denied := q.Has("error")
		if (denied && q.Has("code")) || (!denied && (len(q["code"]) != 1 || strings.TrimSpace(code) == "")) {
			http.Error(w, "Invalid login response.", http.StatusBadRequest)
			return
		}
		if !used.CompareAndSwap(false, true) {
			http.Error(w, "Login already handled.", http.StatusGone)
			return
		}
		if denied {
			http.Error(w, "Twitch authorization declined. You may close this window.", http.StatusForbidden)
		} else {
			io.WriteString(w, "Twitch response received. You may close this window and return to RageGPT.")
		}
		result <- code
	})
}

// Login opens the Twitch consent page and accepts one local PKCE callback.
// The caller exchanges the returned code and verifier and must not log either.
func Login(ctx context.Context, clientID string, open func(string) error) (code, verifier string, err error) {
	if strings.TrimSpace(clientID) == "" || open == nil {
		return "", "", errors.New("Twitch login is not configured")
	}
	if err := ctx.Err(); err != nil {
		return "", "", err
	}
	ctx, cancel := context.WithTimeout(ctx, 3*time.Minute)
	defer cancel()
	ln, err := net.Listen("tcp4", "127.0.0.1:37990")
	if err != nil {
		return "", "", errors.New("cannot start local Twitch callback on port 37990")
	}
	defer ln.Close()
	state := loginNonce()
	verifier = loginNonce()
	result := make(chan string, 1)
	server := &http.Server{Handler: diagnostics.Protect(loginHandler(state, result)), ReadTimeout: 5 * time.Second, WriteTimeout: 5 * time.Second, IdleTimeout: 2 * time.Second, MaxHeaderBytes: 8192, ErrorLog: diagnostics.HTTPLog()}
	stopped := make(chan struct{})
	go func() { defer close(stopped); _ = server.Serve(ln) }()
	defer func() {
		shutdown, stop := context.WithTimeout(context.Background(), time.Second)
		defer stop()
		if server.Shutdown(shutdown) != nil {
			_ = server.Close()
		}
	}()
	failed := make(chan struct{}, 1)
	target := authorizeURL(clientID, state, verifier)
	go func() {
		defer func() {
			if recover() != nil {
				failed <- struct{}{}
			}
		}()
		if open(target) != nil {
			failed <- struct{}{}
		}
	}()
	select {
	case <-ctx.Done():
		return "", "", ctx.Err()
	case <-stopped:
		return "", "", errors.New("Twitch callback listener stopped")
	case <-failed:
		return "", "", errors.New("could not open the Twitch authorization page")
	case c := <-result:
		if c == "" {
			return "", "", errors.New("Twitch authorization declined")
		}
		return c, verifier, nil
	}
}

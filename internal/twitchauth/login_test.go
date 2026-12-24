package twitchauth

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"
)

func TestConsentURL(t *testing.T) {
	state, verifier := loginNonce(), loginNonce()
	u, err := url.Parse(authorizeURL("abc", state, verifier))
	if err != nil || u.Scheme != "https" || u.Host != "id.twitch.tv" || u.Path != "/oauth2/authorize" {
		t.Fatal("bad authorization endpoint")
	}
	if len(verifier) != 43 || len(state) != 43 || state == verifier || strings.Contains(u.String(), verifier) {
		t.Fatal("invalid PKCE nonce")
	}
	d := sha256.Sum256([]byte(verifier))
	for k, want := range map[string]string{"client_id": "abc", "redirect_uri": "http://localhost:37990/callback", "state": state, "code_challenge": base64.RawURLEncoding.EncodeToString(d[:]), "code_challenge_method": "S256", "response_type": "code", "scope": "user:read:chat user:write:chat", "force_verify": "true"} {
		if u.Query().Get(k) != want {
			t.Errorf("bad field %s", k)
		}
	}
}

func TestCallbackValidation(t *testing.T) {
	result := make(chan string, 2)
	handler := loginHandler("private-state", result)
	request := func(method, host, path string, want int) {
		t.Helper()
		r := httptest.NewRequest(method, path, nil)
		r.Host = host
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want || strings.Contains(w.Body.String(), "private") || w.Header().Get("Cache-Control") != "no-store" {
			t.Errorf("unexpected response %d, expected %d", w.Code, want)
		}
	}
	const good = "/callback?state=private-state&code=private-code"
	const host = "localhost:37990"
	request("POST", host, good, 404)
	request("GET", "localhost:9000", good, 404)
	request("GET", "example.com:37990", good, 404)
	request("GET", host, "/wrong"+good, 404)
	for _, q := range []string{"code=x", "state=bad&code=x", "state=private-state", "state=private-state&code=x&state=y", "state=private-state&code=x&code=y", "state=private-state&code=x&error=no"} {
		request("GET", host, "/callback?"+q, 400)
	}
	if len(result) != 0 {
		t.Fatal("invalid callback consumed session")
	}
	request("GET", host, good, 200)
	request("GET", host, good, 410)
	if len(result) != 1 || <-result != "private-code" {
		t.Fatal("expected one callback")
	}
	handler = loginHandler("private-state", result)
	request("GET", host, "/callback?state=private-state&error=private-error", 403)
	if len(result) != 1 || <-result != "" {
		t.Fatal("denial not delivered")
	}
}

func TestLoginLifecycle(t *testing.T) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	challenge := make(chan string, 1)
	code, v, err := Login(ctx, "local-client", func(target string) error {
		u, err := url.Parse(target)
		if err != nil {
			return err
		}
		challenge <- u.Query().Get("code_challenge")
		req, err := http.NewRequestWithContext(ctx, "GET", "http://127.0.0.1:37990/callback?code=local-code&state="+u.Query().Get("state"), nil)
		if err != nil {
			return err
		}
		req.Host = "localhost:37990"
		client := http.Client{Transport: &http.Transport{DisableKeepAlives: true}}
		resp, err := client.Do(req)
		if err != nil {
			return err
		}
		resp.Body.Close()
		return nil
	})
	if err != nil || code != "local-code" || v == "" {
		t.Fatalf("loopback login failed: %v", err)
	}
	digest := sha256.Sum256([]byte(v))
	if base64.RawURLEncoding.EncodeToString(digest[:]) != <-challenge {
		t.Fatal("verifier mismatch")
	}
}

func TestLoginFailure(t *testing.T) {
	_, v, err := Login(context.Background(), "client", func(s string) error { return errors.New("private " + s) })
	if err == nil || strings.Contains(err.Error(), "private") || v != "" {
		t.Fatal("browser error not redacted")
	}
	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()
	_, _, err = Login(ctx, "client", func(string) error { return nil })
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("unexpected timeout result %v", err)
	}
}

// Package twitchauth manages one public-client Twitch user authorization.
package twitchauth

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/night5037/e/internal/preview"
)

const issuer = "https://id.twitch.tv/oauth2/"
const users = "https://api.twitch.tv/helix/users?login=" + preview.Channel

var (
	ErrLogin        = errors.New("Twitch login required")
	ErrIdentity     = errors.New("unexpected app, bot account or chat permissions")
	ErrChannel      = errors.New("target broadcaster identity mismatch")
	ErrService      = errors.New("Twitch unavailable or unexpected response")
	ErrStorage      = errors.New("cannot read or update encrypted credentials")
	ErrRevoke       = errors.New("remote revocation unconfirmed; disconnect the app in Twitch Connections")
	errUnauthorized = errors.New("unauthorized")
	errRejected     = errors.New("request rejected")
)

type Session struct {
	mu                  sync.Mutex
	client, bot         string
	vault               Vault
	http                *http.Client
	validation, channel readGuard
}

func New(client, bot, path string, key []byte) (*Session, error) {
	if !regexp.MustCompile("^[a-zA-Z0-9]{1,128}$").MatchString(client) ||
		!regexp.MustCompile("^[1-9][0-9]{0,24}$").MatchString(bot) || bot == preview.BroadcasterID || len(key) != 32 || path == "" {
		return nil, ErrIdentity
	}
	return &Session{client: client, bot: bot, vault: Vault{Path: path, Key: slices.Clone(key), Binding: "ragegpt:" + client + ":" + bot},
		http: &http.Client{Timeout: 12 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}, nil
}

// All destinations are fixed. Never propagate request, response or token text.
func (s *Session) request(ctx context.Context, target, access string, form url.Values, out any) error {
	if form == nil {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, 3*time.Second)
		defer cancel()
	}
	method := "GET"
	var body io.Reader
	if form != nil {
		method = "POST"
		form.Set("client_id", s.client)
		body = strings.NewReader(form.Encode())
	}
	req, err := http.NewRequestWithContext(ctx, method, target, body)
	if err != nil {
		return ErrService
	}
	if form != nil {
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	}
	if access != "" {
		req.Header.Set("Authorization", "Bearer "+access)
	}
	if target == users || target == channelInfo || target == streamInfo || target == chatInfo || target == emoteInfo {
		req.Header.Set("Client-Id", s.client)
	}
	resp, err := s.do(req)
	if err != nil {
		return ErrService
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case 401:
		return errUnauthorized
	case 400:
		return errRejected
	case 200:
	default:
		return ErrService
	}
	if out != nil {
		limit := 65536
		if target == emoteInfo {
			limit = 1 << 20
		}
		data, err := io.ReadAll(io.LimitReader(resp.Body, int64(limit+1)))
		if err != nil || len(data) > limit || json.Unmarshal(data, out) != nil {
			return ErrService
		}
	}
	return nil
}

func (s *Session) exchange(ctx context.Context, form url.Values) (Pair, error) {
	var p Pair
	err := s.request(ctx, issuer+"token", "", form, &p)
	if err == errUnauthorized || err == errRejected {
		return Pair{}, ErrLogin
	}
	if err != nil || !validVaultPair(p) {
		return Pair{}, ErrService
	}
	return p, nil
}

func (s *Session) verify(ctx context.Context, p Pair) (time.Duration, error) {
	var v struct {
		Client  string `json:"client_id"`
		ID      string `json:"user_id"`
		Login   string
		Scopes  []string
		Expires int64 `json:"expires_in"`
	}
	if err := s.request(ctx, issuer+"validate", p.Access, nil, &v); err != nil {
		return 0, err
	}
	if v.Client != s.client || v.ID != s.bot || !strings.EqualFold(v.Login, "ragegpt") ||
		len(v.Scopes) != 2 || !slices.Contains(v.Scopes, "user:read:chat") || !slices.Contains(v.Scopes, "user:write:chat") {
		return 0, ErrIdentity
	}
	if v.Expires <= 0 {
		return 0, errUnauthorized
	}
	var result struct{ Data []struct{ ID, Login string } }
	if err := s.request(ctx, users, p.Access, nil, &result); err != nil {
		return 0, err
	}
	if len(result.Data) != 1 || result.Data[0].ID != preview.BroadcasterID || result.Data[0].Login != preview.Channel {
		return 0, ErrChannel
	}
	return time.Duration(min(v.Expires, 3600)) * time.Second, nil
}

func (s *Session) Authorize(ctx context.Context, open func(string) error) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	code, verifier, err := Login(ctx, s.client, open)
	if err != nil {
		return err
	}
	return s.accept(ctx, code, verifier)
}

func (s *Session) accept(ctx context.Context, code, verifier string) error {
	p, err := s.exchange(ctx, url.Values{"grant_type": {"authorization_code"}, "code": {code}, "code_verifier": {verifier}, "redirect_uri": {Redirect}})
	if err != nil {
		return err
	}
	_, err = s.verify(ctx, p)
	if err == nil && s.vault.Save(p) != nil {
		err = ErrStorage
	}
	if err != nil {
		// Do not retain an accidental authorization of a different account.
		if s.revoke(ctx, p) != nil {
			return errors.Join(err, ErrRevoke)
		}
	}
	return err
}

func (s *Session) load() (Pair, error) {
	p, err := s.vault.Load()
	if errors.Is(err, os.ErrNotExist) {
		return Pair{}, ErrLogin
	}
	if err != nil {
		return Pair{}, ErrStorage
	}
	return p, nil
}

// Check validates on startup and after a downstream 401. Concurrent callers
// reload the latest pair under the same lock, so only one rotates credentials.
func (s *Session) Check(ctx context.Context) (time.Duration, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	_, delay, err := s.checkLocked(ctx)
	return delay, err
}

// ChatCredentials verifies the pinned identity before a fresh subscription.
// Only the access token leaves the session, never the refresh token.
func (s *Session) ChatCredentials(ctx context.Context, expected string) (client, access string, validFor time.Duration, err error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if expected != s.bot {
		return "", "", 0, ErrIdentity
	}
	started := time.Now()
	validated, delay, err := s.checkLocked(ctx)
	if err != nil {
		return "", "", 0, err
	}
	return s.client, validated, max(time.Second, time.Until(started.Add(delay))), nil
}

func (s *Session) checkLocked(ctx context.Context) (string, time.Duration, error) {
	p, err := s.load()
	if err != nil {
		return "", 0, err
	}
	delay, err := s.verify(ctx, p)
	if err == nil {
		return p.Access, delay, nil
	}
	if err != errUnauthorized {
		return "", 0, err
	}
	next, err := s.exchange(ctx, url.Values{"grant_type": {"refresh_token"}, "refresh_token": {p.Refresh}})
	if err == ErrLogin {
		if s.vault.Clear() != nil {
			return "", 0, ErrStorage
		}
		return "", 0, ErrLogin
	}
	if err != nil {
		return "", 0, err
	}
	// A rotated refresh token can be single-use. Persist the pair before
	// network checks, but never authorize work until verification succeeds.
	if s.vault.Save(next) != nil {
		return "", 0, ErrStorage
	}
	delay, err = s.verify(ctx, next)
	if err == errUnauthorized {
		return "", 0, ErrLogin
	}
	if err != nil {
		return "", 0, err
	}
	return next.Access, delay, nil
}

// Watch stops on verification failure. It never opens a login prompt on its own.
func (s *Session) Watch(ctx context.Context, ready func()) error {
	for {
		start := time.Now()
		delay, err := s.Check(ctx)
		if err != nil {
			return err
		}
		ready()
		timer := time.NewTimer(max(time.Second, time.Until(start.Add(delay))))
		select {
		case <-ctx.Done():
			timer.Stop()
			return ctx.Err()
		case <-timer.C:
		}
	}
}

func (s *Session) revoke(ctx context.Context, p Pair) error {
	return s.request(ctx, issuer+"revoke", "", url.Values{"token": {p.Access}}, nil)
}

// Disconnect removes local credentials even if Twitch cannot confirm revocation.
func (s *Session) Disconnect(ctx context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	p, err := s.load()
	if err != nil {
		return err
	}
	err = s.revoke(ctx, p)
	if err != nil {
		err = ErrRevoke
	}
	if s.vault.Clear() != nil {
		return errors.Join(err, ErrStorage)
	}
	return err
}

// PublicError returns only known messages, even for wrapped provider errors.
func PublicError(err error) string {
	for _, safe := range []error{ErrRevoke, ErrStorage, ErrIdentity, ErrChannel, ErrLogin, ErrService} {
		if errors.Is(err, safe) {
			return safe.Error()
		}
	}
	if errors.Is(err, context.DeadlineExceeded) {
		return "Sign-in timed out. Reopen the helper and approve within three minutes."
	}
	return "Sign-in did not complete. Check the default browser, callback port 37990 and Twitch approval."
}

// ResolveLogin binds a typed target to the ID returned by Twitch, never a
// supplied numeric ID or display name.
func (s *Session) ResolveLogin(ctx context.Context, login string) (string, error) {
	if !regexp.MustCompile("^[a-z0-9_]{1,25}$").MatchString(login) {
		return "", ErrIdentity
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	access, _, err := s.checkLocked(ctx)
	if err != nil {
		return "", err
	}
	var result struct{ Data []struct{ ID, Login string } }
	if err = s.request(ctx, helix+"users?login="+url.QueryEscape(login), access, nil, &result); err != nil {
		return "", err
	}
	if len(result.Data) != 1 || !strings.EqualFold(result.Data[0].Login, login) {
		return "", ErrIdentity
	}
	return result.Data[0].ID, nil
}

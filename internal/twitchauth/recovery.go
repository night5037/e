package twitchauth

import (
	"math/rand/v2"
	"net/http"
	"strconv"
	"time"

	"github.com/night5037/e/internal/diagnostics"
)

// Each fixed read endpoint has independent health. Session.mu serializes
// requests, so only one caller can probe after a hold expires.
type readGuard struct {
	failures int
	until    time.Time
}

func retryAt(h http.Header, now time.Time) time.Time {
	var at time.Time
	value := h.Get("Retry-After")
	if n, err := strconv.ParseUint(value, 10, 32); err == nil {
		at = now.Add(time.Duration(n) * time.Second)
	} else if date, err := http.ParseTime(value); err == nil {
		at = date
	}
	if n, err := strconv.ParseUint(h.Get("Ratelimit-Reset"), 10, 40); err == nil {
		if reset := time.Unix(int64(n), 0); reset.After(at) {
			at = reset
		}
	}
	return at
}

func (s *Session) do(req *http.Request) (*http.Response, error) {
	// Never replay a token exchange, refresh, or revocation.
	if req.Method != http.MethodGet {
		return s.http.Do(req)
	}
	g := &s.validation
	if req.URL.Host == "api.twitch.tv" {
		g = &s.channel
	}
	if time.Now().Before(g.until) {
		return nil, ErrService
	}
	for attempt := 0; ; attempt++ {
		if req.Context().Err() != nil {
			return nil, ErrService
		}
		resp, err := s.http.Do(req.Clone(req.Context()))
		now := time.Now()
		if err == nil && resp.StatusCode < 500 && resp.StatusCode != 429 && resp.StatusCode != 408 {
			*g = readGuard{}
			return resp, nil
		}
		if err == nil {
			g.until = retryAt(resp.Header, now)
			if resp.StatusCode == 429 && !g.until.After(now) {
				g.until = now.Add(time.Minute)
			}
			resp.Body.Close()
		}
		if req.Context().Err() != nil {
			return nil, ErrService
		}
		diagnostics.Record(diagnostics.AuthUnavailable)
		g.failures++
		if g.failures >= 5 && !g.until.After(now.Add(time.Minute)) {
			g.until = now.Add(time.Minute)
		}
		if attempt != 0 || g.until.After(now) {
			return nil, ErrService
		}
		wait := time.NewTimer(time.Duration(100+rand.IntN(151)) * time.Millisecond)
		select {
		case <-req.Context().Done():
			wait.Stop()
			return nil, ErrService
		case <-wait.C:
		}
	}
}

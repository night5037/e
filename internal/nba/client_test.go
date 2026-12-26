package nba

import (
	"context"
	"errors"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

type roundTrip func(*http.Request) (*http.Response, error)

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, text string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(text)), Header: make(http.Header)}
}

const date = "2025-06-22"
const fixture = `{"events":[{"date":"2025-06-23T00:00Z","status":{"type":{"state":"post","completed":true,"name":"STATUS_FINAL"}},"competitions":[{"competitors":[{"homeAway":"home","score":"103","team":{"abbreviation":"OKC","displayName":"Oklahoma City Thunder","location":"Oklahoma City","name":"Thunder"}},{"homeAway":"away","score":"91","team":{"abbreviation":"IND","name":"Pacers"}}]}]}]}`

func TestBoard(t *testing.T) {
	c := New()
	calls := 0
	c.http.Transport = roundTrip(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.String() != endpoint+"20250622" || r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("request")
		}
		return response(200, fixture), nil
	})
	for _, k := range []string{"2025-02-29", "https://example.com", "20250622", "2025-06-22?a"} {
		if _, err := c.Refresh(t.Context(), k); !errors.Is(err, errDate) {
			t.Fatal(k)
		}
	}
	at, err := c.Refresh(t.Context(), date)
	if err != nil {
		t.Fatal(err)
	}
	if again, e := c.Refresh(t.Context(), date); e != nil || !again.Equal(at) {
		t.Fatal("refresh cache")
	}
	for _, args := range [][]string{{date}, {"Pacers", date}, {"okc", date}, {"OKLAHOMA CITY", date}, {"Oklahoma City Thunder", date}} {
		if got := c.Lookup("nba", args, at); !strings.Contains(got, "IND 91–103 OKC (final)") {
			t.Fatal(got)
		}
	}
	if got := c.Lookup("nba", []string{"warriors", date}, at); !strings.Contains(got, "No matching") {
		t.Fatal(got)
	}
	if got := c.Lookup("nba", []string{date}, at.Add(freshness)); !strings.Contains(got, "Refresh") {
		t.Fatal(got)
	}
	if calls != 1 {
		t.Fatal("network on lookup")
	}
}
func TestEasternAndStatuses(t *testing.T) {
	now := time.Date(2025, 6, 23, 0, 15, 0, 0, time.UTC)
	if got, e := day("", now); e != nil || got != date {
		t.Fatal(got)
	}
	for state, want := range map[string]string{"pre": "8:00 PM ET", "in": "in progress", "post": "final", "STATUS_POSTPONED": "postponed", "STATUS_CANCELED": "canceled"} {
		body := strings.Replace(fixture, "post", state, 1)
		if strings.HasPrefix(state, "STATUS_") {
			body = strings.Replace(fixture, "STATUS_FINAL", state, 1)
		}
		games, err := decode([]byte(body), date)
		if err != nil || len(games) != 1 || !strings.Contains(games[0].text, want) {
			t.Fatal(state, games, err)
		}
		if state == "pre" && strings.Contains(games[0].text, "103") {
			t.Fatal("scheduled scores")
		}
	}
	for _, bad := range []string{"{}", `{"events":null}`, strings.Replace(fixture, "IND", "@you", 1), strings.Replace(fixture, "91", "none", 1), strings.Replace(fixture, "2025-06-23", "2025-06-24", 1), strings.Replace(fixture, "away", "home", 1)} {
		if _, err := decode([]byte(bad), date); err == nil {
			t.Fatal("invalid scoreboard")
		}
	}
	c := New()
	c.cache[date] = snapshot{at: now}
	if got := c.Lookup("nba", nil, now); !strings.Contains(got, "No games listed") {
		t.Fatal(got)
	}
}
func TestBackoffAndLimits(t *testing.T) {
	for _, status := range []int{200, 302, 429, 500} {
		c := New()
		calls := 0
		c.http.Transport = roundTrip(func(*http.Request) (*http.Response, error) {
			calls++
			res := response(status, strings.Repeat(" ", maxBody+1))
			res.Header.Set("Location", "https://example.com")
			res.Header.Set("Retry-After", "120")
			return res, nil
		})
		if _, err := c.Refresh(t.Context(), date); err == nil {
			t.Fatal(status)
		}
		if _, err := c.Refresh(t.Context(), date); err != errBusy || calls != 1 {
			t.Fatal("retry", status)
		}
		if status == 429 && time.Until(c.retry) < time.Minute {
			t.Fatal("retry after")
		}
	}
}
func TestPublicScoreboard(t *testing.T) {
	if os.Getenv("RAGEGPT_CHECK_PROVIDERS") != "1" {
		t.Skip("manual public contract")
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	c := New()
	at, err := c.Refresh(ctx, date)
	if err != nil {
		t.Fatal(err)
	}
	if got := c.Lookup("nba", []string{"OKC", date}, at); !strings.Contains(got, "(final)") || !strings.Contains(got, "IND") {
		t.Fatal("no indexed final")
	}
}

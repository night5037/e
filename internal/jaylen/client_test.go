package jaylen

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type roundTrip func(*http.Request) *http.Response

func (f roundTrip) RoundTrip(r *http.Request) (*http.Response, error) { return f(r), nil }
func reply(body string) *http.Response {
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body))}
}

const sample = `{"channel":"yourragegaming","year":2025,"days_indexed":10,"total_gifted":0,"event_counts":{"raid":3,"sub":9,"resub":21,"timeout":967},"source_counts":{"private":10},"recent_days":[{"date":"2025-01-10","total_gifted":8,"total_subs":3}]}`

func TestReadOnly(t *testing.T) {
	c := New()
	var calls atomic.Int32
	c.http.Transport = roundTrip(func(r *http.Request) *http.Response {
		calls.Add(1)
		if !strings.HasPrefix(r.URL.String(), base) || r.Method != "GET" || r.Header.Get("Authorization") != "" || r.URL.Query().Get("year") != "2025" {
			t.Error("unexpected request")
		}
		if strings.HasSuffix(r.URL.Path, "/summary") {
			return reply(sample)
		}
		kind := r.URL.Query().Get("type")
		if kind == "" {
			kind = "sub"
		}
		return reply(`{"channel":"yourragegaming","year":2025,"page":2,"total_pages":3,"total":9,"events":[{"channel":"yourragegaming","date":"2025-01-10","time_utc":"2025-01-10 01:15:00","event_type":"` + kind + `","login":"private","system_msg":"private"},{"event_type":"timeout"}]}`)
	})
	for range 2 {
		if _, err := c.Refresh(t.Context(), "2025:2"); err != nil {
			t.Fatal(err)
		}
	}
	if calls.Load() != 4 {
		t.Fatal("cache missed")
	}
	now := time.Now()
	for line, want := range map[string]string{"events yourragegaming 2025": "raids 3", "eventsearch raid 2025": "raid events 3", "subevents": "resubs 21", "giftvolume 2025": "subscriptions 0", "raids": "page 2/3", "announcements": "01:15", "coverage": "10 indexed days", "eventday 2025-01-10": "gifted 8", "recentevents": "01:15 sub", "events elsewhere": "only", "eventsearch ban": "Choose", "eventsearch bits": "unavailable"} {
		fields := strings.Fields(line)
		got := c.Lookup(fields[0], fields[1:], now)
		if !strings.Contains(got, want) || strings.Contains(got, "private") || strings.Contains(got, "timeout") {
			t.Fatal(line, got)
		}
	}
	if !strings.Contains(c.Lookup("events", nil, now.Add(ttl+time.Second)), "Refresh") {
		t.Fatal("stale")
	}
}
func TestDatesAndRateLimit(t *testing.T) {
	c := New()
	c.http.Transport = roundTrip(func(r *http.Request) *http.Response {
		if strings.HasSuffix(r.URL.Path, "/summary") {
			return reply(sample)
		}
		if r.URL.Query().Get("type") != "" {
			return reply("{}")
		}
		if r.URL.Query().Get("from") != "2025-01-01" || r.URL.Query().Get("to") != "2025-01-01" || r.URL.Query().Has("year") {
			t.Error("date filter")
		}
		return reply(`{"channel":"yourragegaming","year":0,"from":"2025-01-01","to":"2025-01-01","page":1,"total_pages":1,"total":1,"events":[{"date":"2025-01-01","channel":"yourragegaming","event_type":"raid","time_utc":"2025-01-01 02:34:00"}]}`)
	})
	for _, input := range []string{"2025:0", "2025:101", "2025-02-29", "../../", "9999"} {
		if _, err := c.Refresh(t.Context(), input); !errors.Is(err, ErrInvalid) {
			t.Error(input)
		}
	}
	if _, err := c.Refresh(t.Context(), "2025-01-01"); err != nil {
		t.Fatal(err)
	}
	if result := c.Lookup("eventday", []string{"2025-01-01"}, time.Now()); !strings.Contains(result, "02:34 raid") {
		t.Fatal(result)
	}
	c = New()
	c.http.Transport = roundTrip(func(r *http.Request) *http.Response {
		resp := reply("private")
		resp.StatusCode = 429
		resp.Header = http.Header{"Retry-After": {"120"}}
		return resp
	})
	if _, err := c.Refresh(context.Background(), "2025"); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if time.Until(c.retry) < time.Minute {
		t.Fatal("retry ignored")
	}
}

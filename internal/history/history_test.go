package history

import (
	"errors"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"
	_ "time/tzdata"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestHistoryRefreshAndCommands(t *testing.T) {
	c := New()
	var requests atomic.Int32
	now := time.Now().UTC()
	first := now.Add(-time.Hour).Format(time.RFC3339)
	prior := now.Add(-48 * time.Hour).Format(time.RFC3339)
	end := now.Add(-47 * time.Hour).Format(time.RFC3339)
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		requests.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected credentials")
		}
		switch r.URL.String() {
		case endpoint + home + "/streams?limit=100":
			return response(200, `{"streams":[{"id":"521","startedAt":"`+first+`","endedAt":null},{"id":"520","title":"Final @crowd","startedAt":"`+prior+`","endedAt":"`+end+`","peakViewers":17,"category":{"name":"Minecraft"}}]}`), nil
		case endpoint + home + "/streams/521":
			return response(200, `{"id":"521","channel":{"login":"yourragegaming","platform":"twitch"},"events":[{"kind":"raid","data":{"from":"not-stored"}},{"kind":"title","at":"`+first+`","data":{"to":"Current"}}],"categories":{"1":{"name":"A"},"2":{"name":"B"}},"segments":[{"from":"`+first+`","to":"`+first+`","categoryId":"1"},{"categoryId":"2"},{"categoryId":"1"}]}`), nil
		case endpoint + home + "/vods":
			return response(200, `{"vods":[{"id":"untrusted/path","kind":"archive","live":false,"channel":{"login":"yourragegaming","platform":"twitch"},"createdAt":"`+prior+`"},{"id":"123","kind":"archive","live":false,"channel":{"login":"yourragegaming","platform":"twitch"},"createdAt":"`+prior+`","url":"https://example.com"}]}`), nil
		}
		t.Error("unknown request")
		return response(400, ""), nil
	})
	for _, invalid := range []string{"../user", "@alex", "https://example.com", "K", "a/b", "a?c"} {
		if _, err := c.Refresh(t.Context(), invalid); !errors.Is(err, ErrChannel) {
			t.Fatal("invalid channel")
		}
	}
	fetched, err := c.Refresh(t.Context(), "YourRageGaming")
	if err != nil {
		t.Fatal(err)
	}
	if hit, err := c.Refresh(t.Context(), ""); err != nil || !hit.Equal(fetched) {
		t.Fatal("cache missed")
	}
	for name, want := range map[string]string{"coverage": "Gaps do not establish downtime.", "vod": "https://www.twitch.tv/videos/123", "laststream": "Final crowd", "streamhistory": "1h0m0s", "downtime": "in progress", "gamesplayed": "A → B → A", "titles": "Current", "lastplayed": "matching main category"} {
		args := []string{home}
		if name == "lastplayed" {
			args[0] = "minecraft"
		}
		if got := c.Lookup(name, args, fetched); !strings.Contains(got, want) {
			t.Error(name, got)
		}
	}
	if got := c.Lookup("vod", nil, fetched.Add(16*time.Minute)); !strings.Contains(got, "Refresh") {
		t.Fatal("stale")
	}
	if got := c.Lookup("vod", []string{"guest"}, fetched); !strings.Contains(got, "Refresh") {
		t.Fatal("wrong channel")
	}
	if requests.Load() != 3 {
		t.Fatal("unexpected traffic")
	}
	got, _ := c.read(home, fetched)
	if len(got.latest.Events) != 1 || got.latest.Events[0].Data != nil {
		t.Fatal("unrelated event retained")
	}
}

func TestCalendarAndComparison(t *testing.T) {
	zone, err := time.LoadLocation("America/New_York")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 4, 9, 0, 0, 0, time.UTC)
	start := time.Date(2026, 12, 1, 2, 0, 0, 0, time.UTC)
	end := start.Add(time.Hour)
	peak := int64(42)
	a := snapshot{fetched: now, page: page{Streams: []stream{{ID: "20", StartedAt: start, EndedAt: &end, PeakViewers: &peak}}}}
	c := New()
	c.cache[home] = a
	c.cache["guest"] = a
	for _, tc := range []struct{ name, arg, want string }{
		{"calendar", "2026-11", "America/New_York) • indexed start days 30"},
		{"calendar", "2026-12", "none indexed"},
		{"calendar", "2026-13", "Choose"},
		{"calendar", "2027-01", "Future"},
		{"comparison", "7d", "yourragegaming 1 vs guest 1"},
		{"records", "30d", "42 viewers"},
		{"comparison", "24h", "Choose"},
	} {
		got := c.Lookup(tc.name, []string{"guest", tc.arg}, now.In(zone))
		if !strings.Contains(got, tc.want) {
			t.Error(tc.name, tc.arg, got)
		}
	}
	next := 1
	a.NextOffset = &next
	c.cache["guest"] = a
	if !strings.Contains(c.Lookup("comparison", []string{"guest"}, now), "Insufficient") {
		t.Fatal("partial comparison")
	}
	if !strings.Contains(c.Lookup("records", []string{"guest"}, now), "partial") {
		t.Fatal("partial records")
	}
}

func TestHistoryFailureIsolation(t *testing.T) {
	for _, raw := range []string{"{}", "null", `{"streams":[{"id":"1"}]}`, `{"streams":[{"id":"../path","startedAt":"2026-01-01T00:00:00Z"}]}`, strings.Repeat(" ", maxBody) + "{}"} {
		c := New()
		c.http.Transport = transport(func(*http.Request) (*http.Response, error) { return response(200, raw), nil })
		if _, err := c.Refresh(t.Context(), home); !errors.Is(err, ErrUnavailable) {
			t.Fatal("accepted malformed data")
		}
	}
	c := New()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		if r.URL.Query().Get("limit") == "100" {
			return response(200, `{"streams":[]}`), nil
		}
		res := response(429, "")
		res.Header.Set("Retry-After", "120")
		return res, nil
	})
	now, err := c.Refresh(t.Context(), home)
	if err != nil || !strings.Contains(c.Lookup("laststream", nil, now), "No completed") {
		t.Fatal("empty history")
	}
	if c.retry.Before(now.Add(time.Minute)) {
		t.Fatal("rate limit not honored")
	}
	if _, err := c.Refresh(t.Context(), "other"); !errors.Is(err, ErrBusy) {
		t.Fatal("rate limit ignored")
	}
}

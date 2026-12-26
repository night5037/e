package lurkology

import (
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

func TestAggregateAndCache(t *testing.T) {
	c := New()
	var count atomic.Int32
	now := time.Now().UTC()
	from := now.Truncate(24*time.Hour).AddDate(0, 0, -6).Format(time.RFC3339)
	to := now.Format(time.RFC3339)
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		count.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected request")
		}
		switch r.URL.String() {
		case endpoint + "stats?period=7d":
			return response(200, fmt.Sprintf(`{"period":{"name":"7d","from":%q,"to":%q,"days":7},"peakViewers":{"value":120},"avgViewers":{"value":33.5},"hoursStreamed":{"value":2.5},"streams":22,"chatMessages":{"value":0},"uniqueChatters":{"value":0},"days":[{"day":%q,"chatMessages":0,"chatters":null}]}`, from, to, from)), nil
		case endpoint + "chat?period=7d":
			return response(200, fmt.Sprintf(`{"emotes":[{"name":"Yrg","provider":"7tv","uses":73}],"chatters":[{"login":"must-not-retain"}],"perMinute":[{"t":%q,"v":53},{"t":%q,"v":23}]}`, to, from)), nil
		case endpoint + "streams?limit=100":
			return response(200, fmt.Sprintf(`{"streams":[{"id":"live","startedAt":%q,"endedAt":null},{"id":"done","startedAt":%q,"endedAt":%q}],"nextOffset":null}`, to, from, to)), nil
		}
		t.Error("unexpected route")
		return response(404, ""), nil
	})
	if _, err := c.Refresh(t.Context(), "24h"); err == nil || count.Load() != 0 {
		t.Fatal("unsupported period requested")
	}
	for range 2 {
		if _, err := c.Refresh(t.Context(), "7d"); err != nil {
			t.Fatal(err)
		}
	}
	if count.Load() != 3 {
		t.Fatal("request count", count.Load())
	}
	for name, want := range map[string]string{"topemotes": "Yrg (7tv) 73", "peak": "120 peak", "avgviewers": "33.5 average", "hourslive": "2.5 hours", "streamcount": "1 completed", "chatvolume": "0 messages • partial coverage", "uniquechatters": "unavailable", "chatactivity": "53 messages/min"} {
		got := c.Lookup(name, nil, time.Now())
		if !strings.Contains(got, want) || strings.Contains(got, "must-not-retain") {
			t.Error(name, got)
		}
		if !strings.Contains(c.Lookup(name, nil, now.Add(16*time.Minute)), "Refresh") {
			t.Fatal("stale cache", name)
		}
	}
	if !strings.Contains(c.Lookup("peak", []string{"30d"}, time.Now()), "30d") {
		t.Fatal("mixed windows")
	}
	if !strings.Contains(c.Lookup("chatactivity", []string{"other"}, time.Now()), "only") {
		t.Fatal("mixed channels")
	}
}

func TestBackoffAndUnavailable(t *testing.T) {
	c := New()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		res := response(429, "private upstream response")
		res.Header.Set("Retry-After", "70")
		return res, nil
	})
	if _, err := c.Refresh(t.Context(), "7d"); !errors.Is(err, ErrUnavailable) {
		t.Fatal(err)
	}
	if c.retry.Before(time.Now().Add(time.Minute)) {
		t.Fatal("retry-after ignored")
	}
	if _, err := c.Refresh(t.Context(), "30d"); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
	if len(c.cache) != 0 {
		t.Fatal("failure cached as data")
	}
	for _, body := range []string{"{", "null", "{}", strings.Repeat(" ", maxBody) + "{}"} {
		c := New()
		c.http.Transport = transport(func(*http.Request) (*http.Response, error) { return response(200, body), nil })
		if _, err := c.Refresh(t.Context(), "7d"); !errors.Is(err, ErrUnavailable) {
			t.Fatal("malformed response accepted")
		}
	}
}

func TestPartialPage(t *testing.T) {
	next := 100
	h := streams{NextOffset: &next}
	h.Streams = make([]struct {
		ID        string
		StartedAt time.Time
		EndedAt   *time.Time
	}, 1)
	now := time.Now()
	h.Streams[0].ID = "i"
	h.Streams[0].StartedAt = now.Add(-time.Hour)
	h.Streams[0].EndedAt = &now
	if !strings.Contains(h.completed(now.Add(-24*time.Hour), now), "at least 1") {
		t.Fatal("incomplete page")
	}
	if strings.Contains(h.completed(now.Add(-time.Minute), now), "partial") {
		t.Fatal("older rows not needed")
	}
}

// Manual contract check only. Do not print upstream fields, identities or bodies.
func TestPublicChannelContract(t *testing.T) {
	if os.Getenv("RAGEGPT_CHECK_LURKOLOGY") != "1" {
		t.Skip("explicit public API check only")
	}
	snap, err := New().Refresh(t.Context(), "7d")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range []string{"peak", "avgviewers", "hourslive", "streamcount", "chatactivity", "chatvolume", "uniquechatters"} {
		value := snap.Answers[key]
		if value == "" || strings.Contains(value, "unavailable") {
			t.Log(key, "coverage unavailable")
		} else {
			t.Log(key, "aggregate decoded")
		}
	}
}

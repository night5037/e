package seventv

import (
	"errors"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
func result(body string, status int) *http.Response {
	return &http.Response{StatusCode: status, Header: make(http.Header), Body: io.NopCloser(strings.NewReader(body))}
}

const sampleSet = `{"id":"01GJPH918G00070QXXXHQFN17V","name":"Sample","emote_count":1,"emotes":[{"id":"01FJQFH44G000FZHS49NWQSX8A","name":"Alias","data":{"id":"01FJQFH44G000FZHS49NWQSX8A","name":"original","animated":true,"host":{"url":"https://example.com"}}}]}`
const sampleProfile = `{"id":"36926489","platform":"TWITCH","username":"yourragegaming","user":{"id":"01GDF6QCQ000098NW98J2J1FE2"},"emote_set_id":"01GJPH918G00070QXXXHQFN17V","emote_set":` + sampleSet + `}`

func TestRefresh(t *testing.T) {
	c := New()
	var count atomic.Int32
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		count.Add(1)
		if r.Method != "GET" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Error("unexpected auth or method")
		}
		switch r.URL.String() {
		case profileURL:
			return result(sampleProfile, 200), nil
		case globalURL:
			return result(sampleSet, 200), nil
		default:
			t.Error("unrecognized route")
			return result("", 404), nil
		}
	})
	if _, err := c.Refresh(t.Context(), "../other"); !errors.Is(err, ErrChannel) {
		t.Fatal(err)
	}
	now, err := c.Refresh(t.Context(), "YourRageGaming")
	if err != nil {
		t.Fatal(err)
	}
	if _, err = c.Refresh(t.Context(), ""); err != nil || count.Load() != 2 {
		t.Fatal("excess requests", err)
	}
	for _, global := range []bool{false, true} {
		entries := c.Entries(now, global)
		if len(entries) != 1 || entries[0].Name != "Alias" || !entries[0].Animated || entries[0].URL != "https://7tv.app/emotes/"+entries[0].ID {
			t.Fatal(entries)
		}
		entries[0].Name = "mutated"
		if c.Entries(now, global)[0].Name != "Alias" {
			t.Fatal("mutated snapshot")
		}
		if c.Entries(now.Add(16*time.Minute), global) != nil {
			t.Fatal("stale results")
		}
	}
	for key, want := range map[string]string{"set": "1 active", "seventv": "https://7tv.app/users/01GDF6QCQ000098NW98J2J1FE2", "removedemotes": "baseline", "recentlyadded": "baseline"} {
		if got := c.Lookup(key, nil, now); !strings.Contains(got, want) {
			t.Fatal(key, got)
		}
	}
	if got := c.Lookup("set", []string{"global"}, now); !strings.Contains(got, "1 active") {
		t.Fatal(got)
	}
	if got := c.Lookup("set", []string{"other"}, now); got != ErrChannel.Error() {
		t.Fatal(got)
	}
}

func TestPartialAndMissingData(t *testing.T) {
	for _, raw := range []string{"{}", strings.Replace(sampleProfile, "36926489", "1", 1), strings.Replace(sampleProfile, `"emote_count":1`, `"emote_count":2`, 1), strings.Replace(sampleProfile, "Alias", "@someone", 1), strings.Replace(sampleProfile, "01FJQFH44G000FZHS49NWQSX8A", "../not-an-id", 1)} {
		c := New()
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
			if r.URL.String() == globalURL {
				return result(sampleSet, 200), nil
			}
			return result(raw, 200), nil
		})
		if _, err := c.Refresh(t.Context(), channel); !errors.Is(err, ErrUnavailable) {
			t.Fatal("invalid response")
		}
		if c.Entries(time.Now(), false) != nil || len(c.Entries(time.Now(), true)) != 1 {
			t.Fatal("inconsistent snapshots")
		}
	}
	c := New()
	c.http.Transport = transport(func(*http.Request) (*http.Response, error) {
		r := result("", 429)
		r.Header.Set("Retry-After", "120")
		return r, nil
	})
	_, _ = c.Refresh(t.Context(), channel)
	if c.retry.Before(time.Now().Add(time.Minute)) {
		t.Fatal("backoff ignored")
	}
	if _, err := c.Refresh(t.Context(), channel); !errors.Is(err, ErrBusy) {
		t.Fatal(err)
	}
}

func TestObservedChanges(t *testing.T) {
	c := New()
	now := time.Now().UTC()
	a := snapshot{at: now, id: "set", userID: "owner", entries: []Entry{{ID: "1", Name: "A"}, {ID: "2", Name: "B"}}}
	b := snapshot{at: now.Add(2 * time.Minute), id: "set", userID: "owner", entries: []Entry{{ID: "1", Name: "a"}, {ID: "2", Name: "B"}, {ID: "3", Name: "C"}}}
	c.observe(a)
	c.observe(b)
	if got := c.Lookup("recentlyadded", nil, b.at); !strings.Contains(got, "2 added • C, a") {
		t.Fatal(got)
	}
	if got := c.Lookup("removedemotes", nil, b.at); !strings.Contains(got, "1 removed • A") {
		t.Fatal(got)
	}
	for i := 0; i < 3; i++ {
		b.at = b.at.Add(time.Minute)
		switch i {
		case 0:
			c.gap = true
		case 1:
			b.id = "another"
		case 2:
			b.at = b.at.Add(time.Hour)
		}
		c.observe(b)
		if !c.previous.IsZero() || len(c.removals)+len(c.additions) != 0 {
			t.Fatal("fabricated changes")
		}
	}
	b.at = b.at.Add(time.Minute)
	b.entries = []Entry{}
	c.observe(b)
	if c.Entries(b.at, false) == nil || len(c.removals) != 3 {
		t.Fatal("missing verified empty set")
	}
}

// Optional offline contract test. Keep large captured provider payloads outside Git.
func TestRecordedSets(t *testing.T) {
	dir := os.Getenv("RAGEGPT_7TV_FIXTURES")
	if dir == "" {
		t.Skip("no recorded 7TV payloads")
	}
	c := New()
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		key := "7yrg"
		if r.URL.String() == globalURL {
			key = "seven"
		}
		f, err := os.Open(filepath.Join(dir, key))
		if err != nil {
			return nil, err
		}
		return &http.Response{StatusCode: 200, Body: f}, nil
	})
	at, err := c.Refresh(t.Context(), channel)
	if err != nil {
		t.Fatal(err)
	}
	for _, global := range []bool{false, true} {
		entries := c.Entries(at, global)
		if len(entries) == 0 {
			t.Fatalf("missing recorded set, global=%v", global)
		}
		t.Logf("global=%v decoded=%d", global, len(entries))
	}
}

package potat

import (
	"context"
	"io"
	"net/http"
	"os"
	"strings"
	"testing"
	"time"
)

const sample = `{"data":[{"emoteID":"25","emoteCode":"Kappa","emotePrefix":"","emoteSuffix":"Kappa","emoteURL":"https://static-cdn.jtvnw.net/emoticons/v2/25/default/dark/3.0","emoteSetID":"0","emoteAssetType":"STATIC","emoteState":"ACTIVE","emoteType":"GLOBALS"}],"duration":320.045,"statusCode":200}`

type transport func(*http.Request) (*http.Response, error)

func (f transport) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func fixture(t *testing.T, status int, body string) *Client {
	t.Helper()
	c := New()
	calls := 0
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		calls++
		if calls > 1 || r.Method != "GET" || r.URL.String() != "https://api.potat.app/twitch/emotes?id=25" || r.Header.Get("Authorization") != "" || r.Header.Get("Cookie") != "" {
			t.Fatal("unexpected request")
		}
		return &http.Response{StatusCode: status, Header: http.Header{"Retry-After": {"250"}, "Location": {"https://example.org/"}}, Body: io.NopCloser(strings.NewReader(body))}, nil
	})
	return c
}

func TestCache(t *testing.T) {
	c := fixture(t, 200, sample)
	ctx := context.Background()
	for _, id := range []string{"", "025", "25&q=1", "https://example.org", "Kappa"} {
		if _, err := c.Refresh(ctx, id); err != ErrInvalid {
			t.Fatalf("accepted %q", id)
		}
	}
	at, err := c.Refresh(ctx, "25")
	if err != nil {
		t.Fatal(err)
	}
	if second, err := c.Refresh(ctx, "25"); err != nil || second != at {
		t.Fatal("cache miss")
	}
	if _, err := c.Refresh(ctx, "26"); err != ErrBusy {
		t.Fatal("rate limit missing")
	}
	for name, want := range map[string]string{"emote": "Active Twitch", "emoteid": "Twitch ID 25", "emotelink": "https://static-cdn.jtvnw.net/emoticons/v2/25/default/dark/3.0"} {
		if got := c.Lookup(name, []string{"Kappa"}, at); !strings.Contains(got, want) {
			t.Fatal(got)
		}
		if got := c.Lookup(name, []string{"kappa"}, at); !strings.Contains(got, "No fresh") {
			t.Fatal(got)
		}
		if got := c.Lookup(name, []string{"Kappa"}, at.Add(ttl)); !strings.Contains(got, "No fresh") {
			t.Fatal(got)
		}
		if got := c.Lookup(name, nil, at); !strings.Contains(got, "Usage") {
			t.Fatal(got)
		}
	}
	c.entries["26"] = entry{"Kappa", at}
	if got := c.Lookup("emoteid", []string{"Kappa"}, at); !strings.Contains(got, "Multiple") {
		t.Fatal(got)
	}
}

func TestReject(t *testing.T) {
	for _, body := range []string{"{}", sample + "garbage", sample + strings.Repeat(" ", maxBytes), strings.Replace(sample, "ACTIVE", "DELETED", 1), strings.Replace(sample, "Kappa", "Kappa @user", 1), strings.Replace(sample, "25", "26", 1), strings.Replace(sample, "static-cdn.jtvnw.net", "example.org", 1)} {
		c := fixture(t, 200, body)
		if _, err := c.Refresh(context.Background(), "25"); err != ErrUnavailable || len(c.entries) != 0 {
			t.Fatal("untrusted response accepted")
		}
	}
	for _, status := range []int{302, 429, 500} {
		c := fixture(t, status, sample)
		_, err := c.Refresh(context.Background(), "25")
		if err == nil || len(c.entries) != 0 {
			t.Fatal("HTTP error accepted")
		}
		if status == 429 && (err != ErrBusy || time.Until(c.retry) < 249*time.Second) {
			t.Fatal("retry-after ignored")
		}
	}
}

func TestPublicExample(t *testing.T) {
	if os.Getenv("RAGEGPT_CHECK_POTAT") != "1" {
		t.Skip("live public API check disabled")
	}
	c := New()
	at, err := c.Refresh(context.Background(), "25")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(c.Lookup("emoteid", []string{"Kappa"}, at), "Twitch ID 25") {
		t.Fatal("sample changed")
	}
}

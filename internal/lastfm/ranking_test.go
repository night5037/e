package lastfm

import (
	"context"
	"fmt"
	"net/http"
	"strings"
	"testing"
	"testing/synctest"
	"unicode/utf8"
)

func TestListenerRanking(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New()
		c.key = "test"
		counts := map[string]int{}
		for i := 0; i < 19; i++ {
			id := fmt.Sprintf("%02d", i)
			c.users[id] = &profile{name: "fm" + id, login: "twitch" + id, share: true}
			counts["fm"+id] = i
		}
		c.users["19"] = &profile{name: "fm17", login: "duplicate", share: true}
		c.Visible = func(_ context.Context, _, id string) bool { return id != "18" }
		calls := 0
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
			q := r.URL.Query()
			if q.Has("period") || q.Get("username") == "fm18" {
				t.Fatal("unexpected lookup")
			}
			if q.Get("method") == "user.getRecentTracks" {
				return fixture(`{"recenttracks":{"track":[{"name":"Aye Rage","artist":{"#text":"Benji Blue Bills"}}]}}`)
			}
			if q.Get("artist") != "Benji Blue Bills" || q.Get("username") == "" {
				t.Fatal("bad artist or listener")
			}
			calls++
			n := counts[q.Get("username")]
			if q.Get("method") == "artist.getInfo" {
				return fixture(fmt.Sprintf(`{"artist":{"name":"Benji Blue Bills","stats":{"userplaycount":"%d","playcount":"999999"}}}`, n))
			}
			if q.Get("method") != "track.getInfo" || q.Get("track") != "Aye Rage" {
				t.Fatal("bad song request")
			}
			return fixture(fmt.Sprintf(`{"track":{"name":"Aye Rage","artist":{"name":"Benji Blue Bills"},"userplaycount":%d,"playcount":999999}}`, 18-n))
		})
		run := func(q string) string { return c.Chat(t.Context(), "04", "", "whoknows", []string{q}) }
		got := run("Benji Blue Bills")
		for _, s := range []string{"1. twitch17 (17)", "15. twitch03 (3)", "all time"} {
			if !strings.Contains(got, s) {
				t.Fatal(got)
			}
		}
		if strings.Contains(got, "duplicate") || strings.Contains(got, "twitch18") || strings.Contains(got, "16.") {
			t.Fatal(got)
		}
		song := run("")
		if !strings.Contains(song, `Who knows "Aye Rage" by Benji Blue Bills`) || !strings.Contains(song, "1. twitch00 (18)") || !strings.Contains(song, "15. twitch14 (4)") {
			t.Fatal(song)
		}
		before := calls
		if run("Benji Blue Bills / Aye Rage") != song || run("Aye Rage by Benji Blue Bills") != song || calls != before {
			t.Fatal("song cache missed")
		}
		c.Unlink("00")
		if strings.Contains(run(""), "twitch00") {
			t.Fatal("stale user")
		}
	})
}

func TestTop15(t *testing.T) {
	c := New()
	c.key = "test"
	c.users["1"] = &profile{name: "listener", share: true}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		q := r.URL.Query()
		if q.Get("period") != "overall" {
			t.Fatal("not all time")
		}
		var list []string
		for i := 1; i <= 15; i++ {
			list = append(list, fmt.Sprintf(`{"name":"Title%02d%[3]s","artist":{"name":"Band"},"playcount":"%[2]d"}`, i, 101-i, strings.Repeat("界", 50)))
		}
		if q.Get("method") == "user.getTopTracks" {
			return fixture(`{"toptracks":{"track":[` + strings.Join(list, ",") + `]}}`)
		}
		return fixture(`{"topartists":{"artist":[` + strings.Join(list, ",") + `]}}`)
	})
	for _, name := range []string{"topartists", "toptracks", "topsongs"} {
		got := c.Chat(t.Context(), "1", "", name, nil)
		if !strings.Contains(got, "15. Title15") || !strings.Contains(got, "(86)") || utf8.RuneCountInString(got) > 450 || !utf8.ValidString(got) {
			t.Fatal(got)
		}
	}
}

func TestSmallRanking(t *testing.T) {
	c := New()
	c.key = "test"
	c.users["1"] = &profile{name: "user", share: true}
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		return fixture(`{"artist":{"name":"SZA","userplaycount":"91"}}`)
	})
	got := c.Chat(t.Context(), "1", "", "whoknows", []string{"SZA"})
	if !strings.HasSuffix(strings.Split(got, " ● ")[0], "1. user (91)") || !strings.Contains(got, "Apple Music artist search:") {
		t.Fatal(got)
	}
}

func TestTiedAndMissing(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		c := New()
		c.key = "test"
		for _, n := range []string{"zed", "amy", "missing", "zero"} {
			c.users[n] = &profile{name: n, share: true}
		}
		c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
			switch r.URL.Query().Get("username") {
			case "missing":
				return fixture(`{"error":29}`)
			case "zero":
				return fixture(`{"artist":{"name":"SZA","stats":{"userplaycount":"0"}}}`)
			}
			return fixture(`{"artist":{"name":"SZA","stats":{"userplaycount":"7"}}}`)
		})
		got := c.Chat(t.Context(), "amy", "", "whoknows", []string{"SZA"})
		if !strings.Contains(got, "partial 3/4") || !strings.HasSuffix(strings.Split(got, " ● ")[0], "1. amy (7) 2. zed (7)") {
			t.Fatal(got)
		}
	})
}

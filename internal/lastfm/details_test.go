package lastfm

import (
	"net/http"
	"strings"
	"testing"
	"time"
)

func TestDetails(t *testing.T) {
	c := New()
	c.key = "fixture"
	c.secret = "fixture"
	c.http.Transport = transport(func(r *http.Request) (*http.Response, error) {
		switch r.URL.Query().Get("method") {
		case "artist.getInfo":
			return fixture(`{"artist":{"name":"Artist","userplaycount":"9","similar":{"artist":[{"name":"Example"}]},"tags":{"tag":[{"name":"Pop"}]}}}`)
		case "track.getInfo":
			return fixture(`{"track":{"name":"Test","userplaycount":"4"}}`)
		case "user.getTopTracks":
			return fixture(`{"toptracks":{"track":[{"name":"Test","artist":{"name":"Artist"}}]}}`)
		case "user.getTopAlbums":
			return fixture(`{"topalbums":{"album":[{"name":"Record","artist":{"name":"Artist"}}]}}`)
		default:
			return fixture(`{"recenttracks":{"@attr":{"total":"12"},"track":[{"name":"Now","artist":{"#text":"Artist"},"@attr":{"nowplaying":"true"}},{"name":"Old","artist":{"#text":"Artist"},"date":{"uts":"100"}}]}}`)
		}
	})
	for _, who := range []string{"you", "guest"} {
		c.users[who] = &profile{name: who, share: true}
		for action, v := range map[string]string{"artist": "Artist", "track": "Artist / Test", "recent": "", "week": "", "tracks": "7day", "albums": "7day"} {
			status, _ := c.Action(t.Context(), who, action, v)
			if !strings.HasPrefix(status, "Refreshed") {
				t.Fatal(status)
			}
		}
	}
	for cmd, w := range map[string]string{"song": "Now", "recenttracks 1": "Old", "weekplays": "12", "scrobbles": "12", "whoknows Artist": "#1 guest 9, #1 you 9", "plays Artist": "9 plays", "trackplays Artist Test": "4 plays", "artisttags Artist": "Pop", "similarartists Artist": "Example", "toptracks 7day": "Test", "topalbums 7day": "Record"} {
		args := strings.Fields(cmd)
		if got := c.Lookup("you", args[0], args[1:], time.Now()); !strings.Contains(got, w) {
			t.Fatal(cmd, got)
		}
	}
}

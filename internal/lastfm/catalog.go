package lastfm

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

type links struct {
	service, song, artist    string
	directSong, directArtist bool
}
type catalogKey struct {
	songKey
	spotify bool
}
type savedLinks struct {
	links
	until time.Time
}
type catalog struct {
	mu        sync.Mutex
	http      *http.Client
	saved     map[catalogKey]savedLinks
	nextApple time.Time
	token     string
	expires   time.Time
}

func newCatalog() *catalog {
	return &catalog{saved: make(map[catalogKey]savedLinks), http: &http.Client{Timeout: 3 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}

// Read only title, artist and catalog identifiers. No playback or preview requests.
func (c *catalog) read(r *http.Request, out any) bool {
	r.Header.Set("Accept", "application/json")
	r.Header.Set("User-Agent", "RageGPT/1.0 (github.com/night5037/e)")
	res, e := c.http.Do(r)
	if e != nil {
		return false
	}
	defer res.Body.Close()
	if res.StatusCode != 200 {
		return false
	}
	return json.NewDecoder(io.LimitReader(res.Body, 1<<20)).Decode(out) == nil
}
func pathTerm(s string) string { return strings.ReplaceAll(url.QueryEscape(s), "+", "%20") }
func searchLinks(k songKey, spotify bool) links {
	artist := short(k.artist)
	query := strings.TrimSpace(short(k.title) + " " + artist)
	if spotify {
		return links{service: "Spotify", song: "https://open.spotify.com/search/" + pathTerm(query) + "/tracks", artist: "https://open.spotify.com/search/" + pathTerm(artist) + "/artists"}
	}
	return links{service: "Apple Music", song: "https://music.apple.com/us/search?term=" + url.QueryEscape(query), artist: "https://music.apple.com/us/search?term=" + url.QueryEscape(artist)}
}
func (c *catalog) resolve(ctx context.Context, k songKey, spotify bool) links {
	l := searchLinks(k, spotify)
	if c == nil {
		return l
	}
	key := catalogKey{k, spotify}
	c.mu.Lock()
	if cached := c.saved[key]; time.Now().Before(cached.until) {
		c.mu.Unlock()
		return cached.links
	}
	if !spotify {
		if time.Now().Before(c.nextApple) {
			c.mu.Unlock()
			return l
		}
		c.nextApple = time.Now().Add(3 * time.Second)
	}
	c.mu.Unlock()
	ctx, stop := context.WithTimeout(ctx, 2500*time.Millisecond)
	defer stop()
	if spotify {
		c.spotify(ctx, k, &l)
	} else {
		c.apple(ctx, k, &l)
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	if len(c.saved) >= 512 {
		for id := range c.saved {
			delete(c.saved, id)
			break
		}
	}
	ttl := time.Minute
	if l.directArtist && (k.title == "" || l.directSong) {
		ttl = 6 * time.Hour
	}
	c.saved[key] = savedLinks{l, time.Now().Add(ttl)}
	return l
}
func (c *catalog) apple(ctx context.Context, k songKey, l *links) {
	entity := "song"
	if k.title == "" {
		entity = "musicArtist"
	}
	params := url.Values{"country": {"US"}, "media": {"music"}, "entity": {entity}, "limit": {"10"}, "term": {strings.TrimSpace(k.artist + " " + k.title)}}
	req, err := http.NewRequestWithContext(ctx, "GET", "https://itunes.apple.com/search?"+params.Encode(), nil)
	var result struct {
		Results []struct {
			ArtistName, TrackName           string
			TrackID, ArtistID, CollectionID int64
		}
	}
	if err != nil || !c.read(req, &result) {
		return
	}
	for _, x := range result.Results {
		if !strings.EqualFold(clean(x.ArtistName), clean(k.artist)) || x.ArtistID <= 0 {
			continue
		}
		l.artist = fmt.Sprintf("https://music.apple.com/us/artist/%d", x.ArtistID)
		l.directArtist = true
		if k.title != "" && strings.EqualFold(clean(x.TrackName), clean(k.title)) && x.TrackID > 0 && x.CollectionID > 0 {
			l.song = fmt.Sprintf("https://music.apple.com/us/album/%d?i=%d", x.CollectionID, x.TrackID)
			l.directSong = true
			return
		}
	}
}

var spotifyID = regexp.MustCompile("^[a-zA-Z0-9]{22}$")

type spotifyArtist struct{ ID, Name string }

func (c *catalog) spotify(ctx context.Context, k songKey, l *links) {
	id, secret := os.Getenv("RAGEGPT_SPOTIFY_CLIENT_ID"), os.Getenv("RAGEGPT_SPOTIFY_CLIENT_SECRET")
	if id == "" || secret == "" {
		return
	}
	c.mu.Lock()
	token, expires := c.token, c.expires
	c.mu.Unlock()
	if time.Now().After(expires) {
		req, e := http.NewRequestWithContext(ctx, "POST", "https://accounts.spotify.com/api/token", strings.NewReader("grant_type=client_credentials"))
		if e != nil {
			return
		}
		req.SetBasicAuth(id, secret)
		req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
		var auth struct {
			Token string `json:"access_token"`
			TTL   int    `json:"expires_in"`
		}
		if !c.read(req, &auth) || auth.Token == "" {
			return
		}
		token = auth.Token
		c.mu.Lock()
		c.token = token
		c.expires = time.Now().Add(time.Duration(auth.TTL-60) * time.Second)
		c.mu.Unlock()
	}
	kind := "artist"
	q := "artist:" + k.artist
	if k.title != "" {
		kind = "track"
		q += " track:" + k.title
	}
	params := url.Values{"type": {kind}, "q": {q}, "limit": {"10"}, "market": {"US"}}
	r, e := http.NewRequestWithContext(ctx, "GET", "https://api.spotify.com/v1/search?"+params.Encode(), nil)
	if e != nil {
		return
	}
	r.Header.Set("Authorization", "Bearer "+token)
	var res struct {
		Artists struct{ Items []spotifyArtist }
		Tracks  struct {
			Items []struct {
				Name, ID string
				Artists  []spotifyArtist
			}
		}
	}
	if !c.read(r, &res) {
		return
	}
	match := func(a spotifyArtist) bool {
		if !spotifyID.MatchString(a.ID) || !strings.EqualFold(clean(a.Name), clean(k.artist)) {
			return false
		}
		l.artist = "https://open.spotify.com/artist/" + a.ID
		l.directArtist = true
		return true
	}
	for _, a := range res.Artists.Items {
		if match(a) {
			break
		}
	}
	for _, t := range res.Tracks.Items {
		if !spotifyID.MatchString(t.ID) || !strings.EqualFold(clean(t.Name), clean(k.title)) {
			continue
		}
		for _, a := range t.Artists {
			if match(a) {
				l.song = "https://open.spotify.com/track/" + t.ID
				l.directSong = true
				return
			}
		}
	}
}

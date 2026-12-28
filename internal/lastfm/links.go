package lastfm

import (
	"context"
	"crypto/sha256"
	"encoding/base64"
	"fmt"
	"html/template"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Only the chat sender can create a compact link. The public route accepts
// opaque IDs, never a destination supplied by a visitor.
var redirects = struct {
	sync.Mutex
	targets map[string]string
	order   []string
}{targets: map[string]string{}}

func compactLink(dest string) string { return saveLink(dest) }
func saveLink(dest string) string {
	origin := os.Getenv("RAGEGPT_SITE_ORIGIN")
	if origin == "" {
		origin = "https://ragegpt-production.up.railway.app"
	}
	for _, part := range strings.Split(dest, "\n") {
		u, e := url.Parse(part)
		if e != nil || u.Scheme != "https" || u.User != nil {
			return ""
		}
		switch u.Host {
		case "open.spotify.com", "music.apple.com", "www.youtube.com":
		default:
			return ""
		}
	}
	sum := sha256.Sum256([]byte(dest))
	id := base64.RawURLEncoding.EncodeToString(sum[:9])
	redirects.Lock()
	defer redirects.Unlock()
	if _, exists := redirects.targets[id]; !exists {
		if len(redirects.order) >= 8192 {
			delete(redirects.targets, redirects.order[0])
			redirects.order = redirects.order[1:]
		}
		redirects.targets[id] = dest
		redirects.order = append(redirects.order, id)
	}
	return strings.TrimRight(origin, "/") + "/m/" + id
}
func MusicLink(w http.ResponseWriter, r *http.Request) {
	redirects.Lock()
	dest := redirects.targets[r.PathValue("id")]
	redirects.Unlock()
	if dest == "" {
		http.Error(w, "This music link expired. Run ?song or ?wk again in chat.", 410)
		return
	}
	w.Header().Set("Referrer-Policy", "no-referrer")
	if song, artist, ok := strings.Cut(dest, "\n"); ok {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_ = musicPage.Execute(w, []string{song, artist})
		return
	}
	http.Redirect(w, r, dest, http.StatusFound)
}

var musicPage = template.Must(template.New("music").Funcs(template.FuncMap{"search": func(s string) bool { return strings.Contains(s, "/search") }}).Parse(`<!doctype html><html lang="en"><meta name="viewport" content="width=device-width,initial-scale=1"><title>RageGPT music</title><body><h1>RageGPT music</h1><p><a href="{{index . 0}}">Song{{if search (index . 0)}} search{{end}}</a></p><p><a href="{{index . 1}}">Artist{{if search (index . 1)}} search{{end}}</a></p></body></html>`))

func (c *Client) EnableCatalog() { c.catalog = newCatalog() }

func (l links) render(track, compact bool, yt string) string {
	render := func(label, href string, direct bool) string {
		if !direct {
			label += " search"
		}
		if compact && len(href) > 55 {
			href = compactLink(href)
		}
		return label + ": " + href
	}
	if !track {
		return " ● " + render(l.service+" artist", l.artist, l.directArtist)
	}
	out := " ● " + render(l.service, l.song, l.directSong) + " ● " + render("Artist", l.artist, l.directArtist)
	if yt != "" {
		out += " ● " + render("YouTube", yt, false)
	}
	return out
}

func (c *Client) nowPlaying(ctx context.Context, user, target string, p *profile, pref string) string {
	c.mu.Lock()
	if user == target && (pref == "apple" || pref == "spotify") {
		if c.users[target] != p {
			c.mu.Unlock()
			return "Last.fm selection changed. Retry."
		}
		old := p.spotify
		p.spotify = pref == "spotify"
		if old != p.spotify && c.saveLocked() != nil {
			p.spotify = old
			c.mu.Unlock()
			return storageMessage
		}
	}
	spotify := p.spotify
	c.mu.Unlock()
	var recent response
	if !c.request(ctx, "user.getRecentTracks", url.Values{"user": {p.name}, "limit": {"1"}}, false, &recent) || len(recent.Recenttracks.Track) == 0 {
		return "No recent song found on Last.fm."
	}
	track := recent.Recenttracks.Track[0]
	k := songKey{track.Artist.Text, track.Name}
	if k.artist == "" {
		k.artist = track.Artist.Name
	}
	if clean(k.artist) == "" || clean(k.title) == "" || len(k.artist)+len(k.title) > 500 {
		return "Last.fm returned incomplete song information."
	}
	playing := track.Attr.NowPlaying == "true"
	who := "You last played "
	if playing {
		who = "You are currently playing "
	}
	if user != target {
		who = p.name + " last played "
		if playing {
			who = p.name + " is currently playing "
		}
	}
	// A now-playing entry has not yet been included in the completed scrobbles.
	check, cancel := context.WithTimeout(ctx, 3*time.Second)
	count, ok := c.count(check, p, k)
	cancel()
	plays := ""
	if ok && count >= 0 && count < 1<<62 {
		if playing {
			count++
		}
		if count > 0 {
			plays = fmt.Sprintf(" (Play #%d)", count)
		}
	}
	l := c.catalog.resolve(ctx, k, spotify)
	c.mu.Lock()
	same := c.users[target] == p
	c.mu.Unlock()
	if !same {
		return "Last.fm selection changed. Retry."
	}
	body := "🎵 " + who + short(k.title) + " by " + short(k.artist) + plays
	yt := "https://www.youtube.com/results?search_query=" + url.QueryEscape(short(k.artist)+" "+short(k.title))
	suffix := l.render(true, false, yt)
	if utf8.RuneCountInString(body+suffix) > 450 {
		suffix = l.render(true, true, yt)
	}
	return body + suffix
}

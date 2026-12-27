package preview

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/night5037/e/internal/command"
)

type chatFixtures struct{ t *testing.T }

func (m chatFixtures) RoundTrip(r *http.Request) (*http.Response, error) {
	q := r.URL.Query()
	var body string
	switch r.URL.Host {
	case "geocoding-api.open-meteo.com":
		if q.Get("name") != "New York City" {
			m.t.Error(q.Get("name"))
		}
		body = `{"results":[{"name":"New York","feature_code":"ADM1"},{"name":"New York City","feature_code":"PPL","country_code":"US","admin1":"New York","timezone":"America/New_York","latitude":40.7,"longitude":-74}]}`
	case "api.open-meteo.com":
		body = fmt.Sprintf(`{"utc_offset_seconds":-18000,"current":{"time":%d,"temperature_2m":44.5,"weather_code":0}}`, time.Now().Unix())
	case "graphql.anilist.co":
		var payload struct{ Variables map[string]string }
		if json.NewDecoder(r.Body).Decode(&payload) != nil || payload.Variables["name"] != "jujutsu kaisen" {
			m.t.Error("wrong anime query")
		}
		body = `{"data":{"Page":{"media":[{"id":113415,"isAdult":false,"type":"ANIME","title":{"english":"Jujutsu Kaisen"},"format":"TV","episodes":24,"genres":["Action"]}]}}}`
	case "site.api.espn.com":
		d, e := time.Parse("20060102", q.Get("dates"))
		if e != nil {
			m.t.Error(e)
		}
		body = fmt.Sprintf(`{"events":[{"date":"%sT20:00Z","status":{"type":{"state":"post","completed":true}},"competitions":[{"competitors":[{"homeAway":"away","score":101,"team":{"abbreviation":"NY"}},{"homeAway":"home","score":"96","team":{"abbreviation":"MIA"}}]}]}]}`, d.Format(time.DateOnly))
	case "www.omdbapi.com":
		if q.Get("t") != "the dark knight" || q.Get("apikey") != "test-key" {
			m.t.Error("bad movie request")
		}
		body = `{"Response":"True","Type":"movie","Title":"The Dark Knight","Year":"2008","Runtime":"152 min","Actors":"Christian Bale","Director":"Christopher Nolan"}`
	case "store.steampowered.com":
		if q.Get("term") != "counter-strike 2" {
			m.t.Error(q.Get("term"))
		}
		body = `{"items":[{"type":"app","id":730,"name":"Counter-Strike 2"}]}`
	case "api.steampowered.com":
		if q.Get("appid") != "730" {
			m.t.Error("wrong Steam ID")
		}
		body = `{"response":{"result":1,"player_count":12345}}`
	case "pokeapi.co":
		if r.URL.Path != "/api/v2/pokemon/mr-mime/" {
			m.t.Error("unexpected Pokemon path")
		}
		body = `{"id":122,"name":"mr-mime","types":[{"slot":1,"type":{"name":"psychic"}}]}`
	case "api.lurkology.com":
		if strings.HasSuffix(r.URL.Path, "/streams") {
			parts := strings.Split(r.URL.Path, "/")
			body = fmt.Sprintf(`{"streams":[{"id":"8","startedAt":"2020-01-01T12:00:00Z","endedAt":"2020-01-01T13:00:00Z","title":"recording for %s"}]}`, parts[len(parts)-2])
		} else {
			body = "{}"
		}
	default:
		m.t.Error("unexpected provider", r.URL.Host)
		body = "{}"
	}
	return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(body)), Header: make(http.Header)}, nil
}

// Exercise command dispatch and response content as a viewer. A usage
// message, stale dashboard prompt or generic failure cannot pass this test.
func TestChatProviders(t *testing.T) {
	saved := http.DefaultTransport
	http.DefaultTransport = chatFixtures{t}
	defer func() { http.DefaultTransport = saved }()
	t.Setenv("RAGEGPT_OMDB_API_KEY", "test-key")
	eastern, e := time.LoadLocation("America/New_York")
	if e != nil {
		t.Fatal(e)
	}
	for _, tc := range []struct{ line, want string }{
		{"?weather new york", "44.5°F"}, {"?wx NYC", "New York City"},
		{"?anime jjk", "Jujutsu Kaisen"}, {"?movie TDK", "152 min"}, {"?cast TDK", "Christian Bale"}, {"?director TDK", "Christopher Nolan"},
		{"?nba Knicks", "NY 101–96 MIA"}, {"?nba NYK 12-25-2026", "12-25-2026"}, {"?nba New York Knicks tomorrow", time.Now().In(eastern).AddDate(0, 0, 1).Format("01-02-2006")},
		{"?nba", time.Now().In(eastern).Format("01-02-2006")},
		{"?laststream", "recording for ragegpt"}, {"?laststream @yourragegaming", "recording for yourragegaming"}, {"?lastplayed Minecraft @guest", "Lurkology • guest"},
		{"?steamplayers CS2", "12345 concurrent players"}, {"?steamplayers Counter Strike 2", "12345 concurrent players"}, {"?pokemon Mr. Mime", "psychic"},
	} {
		t.Run(tc.line, func(t *testing.T) {
			req, err := command.LiveParse(command.Input{Text: tc.line, UserID: "42"})
			if err != nil {
				t.Fatal(err)
			}
			got, err := NewPublicLookup("ragegpt")(t.Context(), req)
			if err != nil || !strings.Contains(got, tc.want) {
				t.Errorf("got %q %v, want %q", got, err, tc.want)
			}
		})
	}
}

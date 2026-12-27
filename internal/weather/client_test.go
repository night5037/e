package weather

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"testing"
	"time"
)

type mock func(*http.Request) (*http.Response, error)

func (m mock) RoundTrip(r *http.Request) (*http.Response, error) { return m(r) }
func response(status int, body string) *http.Response {
	return &http.Response{StatusCode: status, Body: io.NopCloser(strings.NewReader(body)), Header: http.Header{}}
}
func TestClock(t *testing.T) {
	c := New()
	now := time.Date(2026, 12, 24, 20, 0, 0, 0, time.UTC)
	for _, tc := range []struct{ name, args, want string }{
		{"time", "Asia/Tokyo", "2026-12-25 05:00"},
		{"time", "Local", "IANA"},
		{"timeconvert", "2026-12-24 20:00 America/New_York Europe/London", "2026-12-25 01:00"},
		{"timeconvert", "2026-03-08 02:30 America/New_York UTC", "unambiguous"},
		{"timeconvert", "2026-11-01 01:30 America/New_York UTC", "unambiguous"},
		{"timeconvert", "2026-12-24 20:00 Bad/Location Europe/London", "IANA"},
		{"until", "2026-12-25", "0d 4h"},
		{"until", "2026-12-25 America/New_York", "0d 9h"},
		{"until", "2026-12-22", "arrived"},
		{"weekday", "2026-12-24", "Thursday"},
		{"weekday", "2026-02-29", "YYYY"},
	} {
		if got := c.Lookup(tc.name, strings.Fields(tc.args), now); !strings.Contains(got, tc.want) {
			t.Error(tc, got)
		}
	}
}
func TestReadCity(t *testing.T) {
	c := New()
	calls := 0
	now := time.Now().UTC().Truncate(time.Hour).Add(14 * time.Minute)
	c.http.Transport = mock(func(r *http.Request) (*http.Response, error) {
		calls++
		if r.URL.Scheme != "https" || r.Header.Get("Cookie") != "" || r.Header.Get("Authorization") != "" {
			t.Fatal("request")
		}
		switch r.URL.Host {
		case "geocoding-api.open-meteo.com":
			if r.URL.Query().Get("name") != "Miami" {
				t.Fatal("city", r.URL)
			}
			return response(200, `{"results":[{"name":"Miami","admin1":"Oklahoma","feature_code":"PPL"},{"name":"Miami","admin1":"Florida","country_code":"US","timezone":"UTC","latitude":25.7617,"longitude":-80.1918,"feature_code":"PPLA2"}]}`), nil
		case "api.open-meteo.com":
			if r.URL.Query().Get("latitude") != "25.762" || r.URL.Query().Get("timeformat") != "unixtime" {
				t.Fatal("forecast", r.URL)
			}
			var hours, days []int64
			for i := 0; i < 8; i++ {
				hours = append(hours, now.Truncate(time.Hour).Add(time.Duration(i)*time.Hour).Unix())
			}
			for i := 0; i < 4; i++ {
				days = append(days, now.Truncate(24*time.Hour).AddDate(0, 0, i).Unix())
			}
			raw, _ := json.Marshal(map[string]any{"utc_offset_seconds": 0,
				"current": map[string]any{"temperature_2m": 78.5, "weather_code": 2, "time": time.Now().Unix()},
				"daily":   map[string]any{"time": days, "temperature_2m_max": []int{80, 81, 82, 83}, "sunrise": []int64{days[0] + 6*3600}, "sunset": []int64{days[0] + 18*3600}},
				"hourly":  map[string]any{"time": hours, "precipitation_probability": []int{99, 4, 5, 6, 7, 8, 64, 95}},
			})
			return response(200, string(raw)), nil
		}
		t.Fatal("unexpected host")
		return nil, nil
	})
	at, err := c.Refresh(t.Context(), "Miami FL")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := c.Refresh(t.Context(), "miami, fl"); err != nil || calls != 2 {
		t.Fatal(calls, err)
	}
	s := c.cities["miami, fl"]
	s.at = now
	c.cities["miami, fl"] = s
	for k, w := range map[string]string{"weather": "78.5°F • partly cloudy", "forecast": "82°F", "rain": "64%", "sunset": "18:00 UTC"} {
		got := c.Lookup(k, []string{"Miami FL"}, now)
		if !strings.Contains(got, w) || !strings.Contains(got, "Open-Meteo") || !strings.Contains(got, "Miami, Florida, US") {
			t.Error(k, got)
		}
	}
	for _, when := range []time.Time{now.Add(-1), now.Add(ttl)} {
		if !strings.Contains(c.Lookup("weather", []string{"miami fl"}, when), "Refresh") {
			t.Fatal("stale")
		}
	}
	if _, err := c.Refresh(t.Context(), "Chicago"); err != ErrBusy || at.IsZero() || calls != 2 {
		t.Fatal(calls, err)
	}
}
func TestInputAndProviderFailures(t *testing.T) {
	for _, bad := range []string{"", "123 Main Street", "https://example.org", "Miami, FL, USA", "@someone", "a", "Seattle 98101"} {
		if city(bad) != "" {
			t.Error(bad)
		}
	}
	for _, status := range []int{429, 302, 200, 500} {
		c := New()
		c.http.Transport = mock(func(r *http.Request) (*http.Response, error) {
			res := response(status, `{"results":[{"name":"Other"}]}`)
			res.Header.Set("Location", "https://other.invalid/")
			return res, nil
		})
		if _, err := c.Refresh(t.Context(), "Tokyo"); err == nil {
			t.Fatal(status)
		}
	}
	s := snapshot{loc: time.UTC}
	for _, name := range []string{"forecast", "rain", "sunset"} {
		if !strings.Contains(s.describe(name, time.Now()), "unavailable") {
			t.Fatal(fmt.Sprint(name))
		}
	}
}

// Package weather reads city-level Open-Meteo forecasts only on an explicit
// dashboard refresh. City data from GeoNames. Non-commercial preview only.
// https://open-meteo.com/en/docs and https://open-meteo.com/en/docs/geocoding-api
package weather

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"
)

const (
	ttl       = 15 * time.Minute
	geocode   = "https://geocoding-api.open-meteo.com/v1/search"
	forecast  = "https://api.open-meteo.com/v1/forecast"
	maxCities = 12
)

var (
	ErrInvalid     = errors.New("Enter a city such as Miami FL.")
	ErrUnavailable = errors.New("City or forecast unavailable.")
	ErrBusy        = errors.New("Weather refresh rate limited. Try later.")
	cityChars      = regexp.MustCompile(`^[\pL][\pL\pM .’'()-]*$`)
)

type Client struct {
	mu     sync.Mutex
	http   *http.Client
	cities map[string]snapshot
	retry  time.Time
}
type place struct {
	Name, Admin1, Timezone string
	CountryName            string   `json:"country"`
	Country                string   `json:"country_code"`
	Feature                string   `json:"feature_code"`
	Lat                    *float64 `json:"latitude"`
	Lon                    *float64 `json:"longitude"`
}
type report struct {
	Offset  *int `json:"utc_offset_seconds"`
	Current struct {
		Time int64
		Temp *float64 `json:"temperature_2m"`
		Code *int     `json:"weather_code"`
	}
	Hourly struct {
		Time   []int64
		Chance []*int `json:"precipitation_probability"`
	}
	Daily struct {
		Time            []int64
		High            []*float64 `json:"temperature_2m_max"`
		Sunrise, Sunset []*int64
	}
}
type snapshot struct {
	label string
	at    time.Time
	loc   *time.Location
	report
}

func New() *Client {
	return &Client{cities: map[string]snapshot{}, http: &http.Client{Timeout: 4 * time.Second, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
}
func city(raw string) string {
	if len(raw) > 80 {
		return ""
	}
	s := strings.Join(strings.Fields(raw), " ")
	switch strings.ToLower(strings.ReplaceAll(s, ",", "")) {
	case "nyc", "ny", "new york", "new york ny", "new york city", "new york city ny":
		return "New York City"
	case "la", "l.a.":
		return "Los Angeles"
	case "sf":
		return "San Francisco"
	case "dc", "d.c.":
		return "Washington, DC"
	}
	if !strings.Contains(s, ",") {
		if i := strings.LastIndexByte(s, ' '); i > 0 && len(s)-i == 3 {
			suffix := strings.ToUpper(s[i+1:])
			if strings.Contains(" AL AK AZ AR CA CO CT DE DC FL GA HI ID IL IN IA KS KY LA ME MD MA MI MN MS MO MT NE NV NH NJ NM NY NC ND OH OK OR PA RI SC SD TN TX UT VT VA WA WV WI WY ", " "+suffix+" ") {
				s = s[:i] + ", " + suffix
			}
		}
	}
	parts := strings.Split(s, ",")
	if len(parts) > 2 {
		return ""
	}
	for i, p := range parts {
		p = strings.TrimSpace(p)
		if len([]rune(p)) < 2 || !cityChars.MatchString(p) {
			return ""
		}
		parts[i] = p
	}
	return strings.Join(parts, ", ")
}
func (c *Client) get(ctx context.Context, base string, q url.Values, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, base+"?"+q.Encode(), nil)
	if err != nil {
		return ErrUnavailable
	}
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "RageGPT/1 (local weather preview)")
	resp, err := c.http.Do(req)
	if err != nil {
		return ErrUnavailable
	}
	defer resp.Body.Close()
	if resp.StatusCode == 429 {
		c.mu.Lock()
		c.retry = time.Now().Add(5 * time.Minute)
		c.mu.Unlock()
		return ErrBusy
	}
	if resp.StatusCode != 200 {
		return ErrUnavailable
	}
	const limit = 128 << 10
	body, err := io.ReadAll(io.LimitReader(resp.Body, limit+1))
	if err != nil || len(body) > limit || json.Unmarshal(body, out) != nil {
		return ErrUnavailable
	}
	return nil
}
func (c *Client) Refresh(ctx context.Context, key string) (time.Time, error) {
	name := city(key)
	if name == "" {
		return time.Time{}, ErrInvalid
	}
	key = strings.ToLower(name)
	now := time.Now().UTC()
	c.mu.Lock()
	if s, ok := c.cities[key]; ok && now.Before(s.at.Add(ttl)) {
		c.mu.Unlock()
		return s.at, nil
	}
	if now.Before(c.retry) {
		c.mu.Unlock()
		return time.Time{}, ErrBusy
	}
	c.retry = now.Add(3 * time.Second)
	c.mu.Unlock()
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	var result struct{ Results []place }
	base, region := cityRegion(name)
	if err := c.get(ctx, geocode, url.Values{"name": {base}, "count": {"30"}, "language": {"en"}}, &result); err != nil {
		return time.Time{}, err
	}
	// A state or county can rank above the city itself (notably New York).
	for len(result.Results) > 0 && (!strings.HasPrefix(result.Results[0].Feature, "PPL") || !matchesRegion(result.Results[0], region)) {
		result.Results = result.Results[1:]
	}
	if len(result.Results) == 0 {
		return time.Time{}, ErrUnavailable
	}
	p := result.Results[0]
	loc := zone(p.Timezone)
	if loc == nil || !strings.HasPrefix(p.Feature, "PPL") || p.Lat == nil || p.Lon == nil || *p.Lat < -90 || *p.Lat > 90 || *p.Lon < -180 || *p.Lon > 180 || !cityChars.MatchString(p.Name) || len(p.Name) > 80 || len(p.Country) != 2 || !cityChars.MatchString(p.Country) {
		return time.Time{}, ErrUnavailable
	}
	s := snapshot{label: p.Name, loc: loc, at: now}
	if p.Admin1 != p.Name && len(p.Admin1) <= 64 && cityChars.MatchString(p.Admin1) {
		s.label += ", " + p.Admin1
	}
	s.label += ", " + p.Country
	q := url.Values{"latitude": {strconv.FormatFloat(*p.Lat, 'f', 3, 64)}, "longitude": {strconv.FormatFloat(*p.Lon, 'f', 3, 64)}, "timezone": {p.Timezone}, "timeformat": {"unixtime"}, "forecast_days": {"4"}, "temperature_unit": {"fahrenheit"}, "current": {"temperature_2m,weather_code"}, "hourly": {"precipitation_probability"}, "daily": {"temperature_2m_max,sunrise,sunset"}}
	if err := c.get(ctx, forecast, q, &s.report); err != nil {
		return time.Time{}, err
	}
	if s.Offset == nil || *s.Offset < -43200 || *s.Offset > 50400 || s.Current.Time < now.Unix()-3600 || s.Current.Time > now.Unix()+900 || s.Current.Temp == nil || *s.Current.Temp < -200 || *s.Current.Temp > 180 || s.Current.Code == nil {
		return time.Time{}, ErrUnavailable
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	oldest := ""
	for k, v := range c.cities {
		if !now.Before(v.at.Add(ttl)) {
			delete(c.cities, k)
			continue
		}
		if oldest == "" || v.at.Before(c.cities[oldest].at) {
			oldest = k
		}
	}
	if len(c.cities) >= maxCities {
		delete(c.cities, oldest)
	}
	c.cities[key] = s
	return s.at, nil
}
func conditions(code int) string {
	switch code {
	case 0:
		return "clear"
	case 1:
		return "mostly clear"
	case 2:
		return "partly cloudy"
	case 3:
		return "overcast"
	case 45, 48:
		return "fog"
	case 51, 53, 55:
		return "drizzle"
	case 56, 57:
		return "freezing drizzle"
	case 61, 63, 65:
		return "rain"
	case 66, 67:
		return "freezing rain"
	case 71, 73, 75, 77:
		return "snow"
	case 80, 81, 82:
		return "rain showers"
	case 85, 86:
		return "snow showers"
	case 95:
		return "thunderstorms"
	case 96, 99:
		return "thunderstorms with hail"
	}
	return "conditions unavailable"
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	switch name {
	case "weather", "forecast", "rain", "sunset":
	default:
		return timeLookup(name, args, now)
	}
	key := strings.ToLower(city(strings.Join(args, " ")))
	if key == "" {
		return ErrInvalid.Error()
	}
	c.mu.Lock()
	s, ok := c.cities[key]
	c.mu.Unlock()
	if !ok || now.Before(s.at) || !now.Before(s.at.Add(ttl)) {
		return "Refresh this city in the weather dashboard."
	}
	return s.label + " • " + s.describe(name, now.In(s.loc)) + " • Open-Meteo / GeoNames"
}
func (s snapshot) describe(name string, now time.Time) string {
	const missing = "Requested forecast data unavailable."
	switch name {
	case "weather":
		return fmt.Sprintf("%.1f°F • %s • %s", *s.Current.Temp, conditions(*s.Current.Code), time.Unix(s.Current.Time, 0).In(s.loc).Format("15:04 MST"))
	case "rain":
		// Probabilities refer to the hour ending at the provider timestamp.
		peak, n, last := 0, 0, int64(0)
		for i, end := range s.Hourly.Time {
			if end <= now.Unix() {
				continue
			}
			if end > now.Unix()+21600 || n > 0 && end != last+3600 || i >= len(s.Hourly.Chance) || s.Hourly.Chance[i] == nil {
				return missing
			}
			v := *s.Hourly.Chance[i]
			if v < 0 || v > 100 {
				return missing
			}
			peak = max(peak, v)
			last = end
			n++
			if n == 6 {
				return fmt.Sprintf("Peak hourly precipitation chance %d%% • 6 hours ending %s", peak, time.Unix(last, 0).In(s.loc).Format("Mon 15:04 MST"))
			}
		}
	case "forecast", "sunset":
		var highs []string
		for i, ts := range s.Daily.Time {
			// Daily labels use the API's offset. Solar events are real instants.
			day := time.Unix(ts, 0).UTC().Add(time.Duration(*s.Offset) * time.Second)
			if day.Format(time.DateOnly) != now.AddDate(0, 0, len(highs)).Format(time.DateOnly) {
				continue
			}
			if name == "sunset" {
				if i >= len(s.Daily.Sunrise) || i >= len(s.Daily.Sunset) || s.Daily.Sunrise[i] == nil || s.Daily.Sunset[i] == nil {
					return missing
				}
				rise, set := time.Unix(*s.Daily.Sunrise[i], 0).In(s.loc), time.Unix(*s.Daily.Sunset[i], 0).In(s.loc)
				if rise.Format(time.DateOnly) != now.Format(time.DateOnly) || set.Format(time.DateOnly) != now.Format(time.DateOnly) {
					return missing
				}
				return "Sunrise " + rise.Format("15:04 MST") + " • sunset " + set.Format("15:04 MST")
			}
			if i >= len(s.Daily.High) || s.Daily.High[i] == nil || *s.Daily.High[i] < -200 || *s.Daily.High[i] > 180 {
				return missing
			}
			highs = append(highs, fmt.Sprintf("%s %.0f°F", day.Format("Mon 02"), *s.Daily.High[i]))
			if len(highs) == 3 {
				return "Highs • " + strings.Join(highs, ", ")
			}
		}
	}
	return missing
}

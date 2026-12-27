package weather

import "strings"

// Resolve informal regional names to DST-aware IANA locations. Do not map
// local standard-time abbreviations to a fixed UTC offset year-round.
var zones = map[string]string{
	"et": "America/New_York", "est": "America/New_York", "edt": "America/New_York", "eastern": "America/New_York", "ny": "America/New_York", "nyc": "America/New_York", "new york": "America/New_York", "miami": "America/New_York", "atlanta": "America/New_York", "boston": "America/New_York",
	"ct": "America/Chicago", "cst": "America/Chicago", "cdt": "America/Chicago", "central": "America/Chicago", "chicago": "America/Chicago", "houston": "America/Chicago", "dallas": "America/Chicago",
	"mt": "America/Denver", "mst": "America/Denver", "mdt": "America/Denver", "mountain": "America/Denver", "denver": "America/Denver", "phoenix": "America/Phoenix",
	"pt": "America/Los_Angeles", "pst": "America/Los_Angeles", "pdt": "America/Los_Angeles", "pacific": "America/Los_Angeles", "la": "America/Los_Angeles", "los angeles": "America/Los_Angeles", "seattle": "America/Los_Angeles", "sf": "America/Los_Angeles",
	"toronto": "America/Toronto", "vancouver": "America/Vancouver", "hawaii": "Pacific/Honolulu", "alaska": "America/Anchorage",
	"gmt": "UTC", "utc": "UTC", "london": "Europe/London", "uk": "Europe/London", "bst": "Europe/London", "paris": "Europe/Paris", "berlin": "Europe/Berlin", "cet": "Europe/Berlin", "cest": "Europe/Berlin", "tokyo": "Asia/Tokyo", "jst": "Asia/Tokyo", "seoul": "Asia/Seoul", "kst": "Asia/Seoul", "india": "Asia/Kolkata", "sydney": "Australia/Sydney", "melbourne": "Australia/Melbourne", "manila": "Asia/Manila", "singapore": "Asia/Singapore", "lagos": "Africa/Lagos", "dubai": "Asia/Dubai",
}

func ZoneName(value string) string {
	key := strings.ToLower(strings.Join(strings.Fields(strings.ReplaceAll(value, "_", " ")), " "))
	key = strings.TrimSuffix(key, " time")
	if zone, ok := zones[key]; ok {
		return zone
	}
	for _, z := range zones {
		if strings.EqualFold(strings.ReplaceAll(z, "_", " "), key) {
			return z
		}
	}
	return value
}

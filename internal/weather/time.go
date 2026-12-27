package weather

import (
	"fmt"
	"strings"
	"time"
	_ "time/tzdata"
)

func zone(name string) *time.Location {
	if name == "" || name == "Local" || len(name) > 80 || strings.ContainsAny(name, "\\:") || strings.Contains(name, "..") || strings.HasPrefix(name, "/") {
		return nil
	}
	loc, _ := time.LoadLocation(ZoneName(name))
	return loc
}

// Reject wall times in a DST gap or fold instead of guessing an instant.
func localMinute(value string, loc *time.Location) (time.Time, bool) {
	const layout = "2006-01-02 15:04"
	t, e := time.ParseInLocation(layout, value, loc)
	if e != nil || t.Format(layout) != value {
		return time.Time{}, false
	}
	_, offset := t.Zone()
	for _, delta := range []time.Duration{-24 * time.Hour, 24 * time.Hour} {
		_, near := t.Add(delta).Zone()
		if near != offset && t.Add(time.Duration(offset-near)*time.Second).Format(layout) == value {
			return time.Time{}, false
		}
	}
	return t, true
}
func timeLookup(name string, args []string, now time.Time) string {
	const zoneHint = "Use an IANA zone such as America/New_York or UTC."
	const invalid = "Use an unambiguous local date and time outside a clock change."
	const stamp = "2006-01-02 15:04 MST (-07:00)"
	switch name {
	case "time":
		if len(args) != 1 {
			return zoneHint
		}
		loc := zone(args[0])
		if loc == nil {
			return zoneHint
		}
		return loc.String() + " • " + now.In(loc).Format(stamp)
	case "timeconvert":
		if len(args) != 4 {
			return "Use ?timeconvert YYYY-MM-DD HH:MM <from> <to>."
		}
		from, to := zone(args[2]), zone(args[3])
		if from == nil || to == nil {
			return zoneHint
		}
		t, ok := localMinute(args[0]+" "+args[1], from)
		if !ok {
			return invalid
		}
		return from.String() + " " + t.Format(stamp) + " → " + to.String() + " " + t.In(to).Format(stamp)
	case "until":
		if len(args) < 1 || len(args) > 2 {
			return "Use ?until YYYY-MM-DD [zone]."
		}
		loc := time.UTC
		if len(args) == 2 {
			loc = zone(args[1])
			if loc == nil {
				return zoneHint
			}
		}
		t, ok := localMinute(args[0]+" 00:00", loc)
		if !ok {
			return invalid
		}
		label := args[0] + " midnight in " + loc.String()
		if !t.After(now) {
			return label + " has arrived."
		}
		// Unix subtraction avoids time.Duration saturation for distant dates.
		sec := t.Unix() - now.Unix()
		return fmt.Sprintf("%dd %dh %dm %ds until %s", sec/86400, sec/3600%24, sec/60%60, sec%60, label)
	case "weekday":
		if len(args) == 1 {
			if t, err := time.Parse(time.DateOnly, args[0]); err == nil {
				return args[0] + " • " + t.Weekday().String()
			}
		}
		return "Use ?weekday YYYY-MM-DD."
	}
	return ""
}

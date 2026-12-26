package history

import (
	"fmt"
	"strings"
	"time"
)

func (s snapshot) titles() string {
	changes := s.latest.Events
	var result []string
	for i := len(changes) - 1; i >= 0 && len(result) < 3; i-- {
		e := changes[i]
		if e.At.IsZero() || e.Title == "" || e.At.After(s.fetched.Add(time.Minute)) {
			continue
		}
		result = append(result, e.At.UTC().Format("Jan 02 15:04 UTC")+" · "+e.Title)
	}
	if len(result) > 0 {
		return "Latest indexed title changes • " + strings.Join(result, " • ")
	}
	if len(s.Streams) > 0 && s.Streams[0].Title != "" {
		return "Last seen title only • " + clean(s.Streams[0].Title, 150)
	}
	return "Title history unavailable."
}

// Calendar cells represent stream starts, including broadcasts still in progress.
// Boundaries follow the viewer's zone, so a UTC overnight stream is counted once.
func (s snapshot) calendar(month string, loc *time.Location) string {
	start, err := time.ParseInLocation("2006-01", month, loc)
	if err != nil {
		return "Choose a month in YYYY-MM format."
	}
	if start.After(s.fetched) {
		return "Future schedules are not available in recorded history."
	}
	end := start.AddDate(0, 1, 0)
	var days [32]int
	for _, r := range s.Streams {
		if !r.StartedAt.Before(start) && r.StartedAt.Before(end) {
			days[r.StartedAt.In(loc).Day()]++
		}
	}
	labels := []string{}
	for day, count := range days {
		if count == 1 {
			labels = append(labels, fmt.Sprintf("%02d", day))
		} else if count > 1 {
			labels = append(labels, fmt.Sprintf("%02d×%d", day, count))
		}
	}
	suffix := ""
	if !s.covers(start) || end.After(s.fetched) {
		suffix = " • partial month"
	}
	if len(labels) == 0 {
		labels = []string{"none indexed"}
	}
	return fmt.Sprintf("%s (%s) • indexed start days %s%s", month, loc.String(), strings.Join(labels, ", "), suffix)
}

func (s snapshot) covers(start time.Time) bool {
	if len(s.Streams) == 0 {
		return false
	}
	return (s.NextOffset == nil && len(s.Streams) < 100) || !s.Streams[len(s.Streams)-1].StartedAt.After(start)
}
func bounds(args []string, now time.Time) (time.Time, time.Time, bool) {
	days := 30
	if len(args) > 1 {
		switch args[1] {
		case "7d":
			days = 7
		case "30d", "":
		default:
			return time.Time{}, time.Time{}, false
		}
	}
	end := now.UTC().Truncate(24 * time.Hour)
	return end.AddDate(0, 0, -days), end, true
}
func label(start, end time.Time) string {
	return start.Format(time.DateOnly) + " to " + end.AddDate(0, 0, -1).Format(time.DateOnly) + " UTC"
}

type stats struct {
	count         int
	longest, peak stream
	partial       bool
}

func (s snapshot) stats(start, end time.Time) stats {
	result := stats{partial: !s.covers(start) || s.fetched.Before(end)}
	for _, r := range s.Streams {
		if r.StartedAt.Before(start) || !r.StartedAt.Before(end) || r.EndedAt == nil || r.EndedAt.After(end) {
			continue
		}
		result.count++
		if r.duration() > result.longest.duration() {
			result.longest = r
		}
		if r.PeakViewers != nil && *r.PeakViewers >= 0 && (result.peak.PeakViewers == nil || *r.PeakViewers > *result.peak.PeakViewers) {
			result.peak = r
		}
	}
	return result
}

func (s snapshot) records(args []string, now time.Time) string {
	start, end, ok := bounds(args, now)
	if !ok {
		return "Choose 7d or 30d."
	}
	stats := s.stats(start, end)
	parts := []string{label(start, end), "completed broadcasts only"}
	if stats.partial {
		parts = append(parts, "partial coverage")
	}
	if stats.count == 0 {
		return strings.Join(append(parts, "none indexed"), " • ")
	}
	if r := stats.longest; r.ID != "" {
		parts = append(parts, "longest indexed "+r.label()+" (stream "+r.ID+")")
	}
	if r := stats.peak; r.ID != "" {
		parts = append(parts, fmt.Sprintf("highest recorded peak %d viewers, stream %s started %s", *r.PeakViewers, r.ID, r.StartedAt.UTC().Format(time.DateOnly)))
	} else {
		parts = append(parts, "peak unavailable")
	}
	return strings.Join(parts, " • ")
}

func comparison(a, b snapshot, key string, args []string, now time.Time) string {
	start, end, ok := bounds(args, now)
	if !ok {
		return "Choose 7d or 30d."
	}
	x, y := a.stats(start, end), b.stats(start, end)
	prefix := "Lurkology • " + label(start, end) + " • "
	if x.partial || y.partial || x.count == 0 || y.count == 0 {
		return prefix + "Insufficient coverage for a matched comparison."
	}
	text := prefix + fmt.Sprintf("fully contained broadcasts • %s %d vs %s %d", home, x.count, key, y.count)
	if x.peak.PeakViewers != nil && y.peak.PeakViewers != nil {
		text += fmt.Sprintf(" • indexed peaks %d vs %d", *x.peak.PeakViewers, *y.peak.PeakViewers)
	}
	return text
}

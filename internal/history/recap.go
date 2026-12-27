package history

import (
	"fmt"
	"strings"
	"time"
)

// Recap only describes the latest indexed broadcast. Zero selects the full
// broadcast. Positive windows are measured from the request, never the cache.
// Keep remote strings (even titles and category names) out of the reply.
func (c *Client) Recap(minutes int, now time.Time) string {
	if minutes < 0 || minutes > 1440 {
		return "Use -catchup with 1–1440 minutes or omit the interval."
	}
	s, ok := c.read(home, now)
	if !ok {
		return "Refresh stream history for " + home + " in the dashboard."
	}
	const stamp = "2006-01-02 15:04"
	checked := " • checked " + s.fetched.UTC().Format(stamp) + " UTC"
	if len(s.Streams) == 0 || s.Streams[0].StartedAt.After(s.fetched) {
		return "No broadcast indexed yet" + checked + " • " + endpoint + home + "/streams"
	}
	r := s.Streams[0]
	from, through := r.StartedAt, s.fetched
	label := "Latest indexed stream"
	if minutes > 0 {
		label = fmt.Sprintf("Latest stream • last %dm", minutes)
		cutoff := now.Add(-time.Duration(minutes) * time.Minute)
		if cutoff.After(through) {
			return "Refresh stream history for " + home + ". Snapshot predates the requested window."
		}
		if cutoff.After(from) {
			from = cutoff
		}
	}
	ended := r.EndedAt != nil && !r.EndedAt.After(through)
	if ended {
		through = *r.EndedAt
	}
	var facts []string
	if r.StartedAt.Equal(from) {
		facts = append(facts, "started "+from.UTC().Format(stamp)+" UTC")
	}
	source := endpoint + home + "/streams"
	if s.latest.ID == r.ID && s.latest.Channel.matches(home) {
		source += "/" + r.ID
		inRange := func(t time.Time) bool { return !t.Before(from) && !t.After(through) }
		titles, segments := 0, 0
		for _, e := range s.latest.Events {
			if inRange(e.At) {
				titles++
			}
		}
		for _, seg := range s.latest.Segments {
			if inRange(seg.From) && (seg.To.IsZero() || !seg.To.Before(seg.From)) && seg.CategoryID != "" {
				segments++
			}
		}
		if segments > 0 {
			facts = append(facts, fmt.Sprintf("category segments begun %d", segments))
		}
		if titles > 0 {
			facts = append(facts, fmt.Sprintf("title updates %d", titles))
		}
	}
	if ended && !through.Before(from) {
		facts = append(facts, "ended "+through.UTC().Format(stamp)+" UTC")
		if minutes == 0 {
			facts = append(facts, through.Sub(from).Truncate(time.Second).String())
		}
	}
	if len(facts) == 0 {
		facts = append(facts, "no indexed events in this window")
	}
	return label + " • " + strings.Join(facts, " • ") + checked + " • " + source
}

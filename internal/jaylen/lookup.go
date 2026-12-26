package jaylen

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func (p page) render() string {
	if !p.valid {
		return "page unavailable"
	}
	label := fmt.Sprintf("page %d/%d • ", p.number, max(1, p.pages))
	if p.total == 0 {
		return label + "none indexed"
	}
	if len(p.entries) == 0 {
		return label + "no matching public entries on this page"
	}
	return label + strings.Join(p.entries, ", ") + " UTC"
}

func (s snapshot) count(kind string) string {
	if value, ok := s.counts[kind]; ok {
		return value
	}
	return "unavailable"
}

func (c *Client) Lookup(name string, args []string, now time.Time) string {
	c.mu.Lock()
	s := c.current
	c.mu.Unlock()
	var yr, kind, date string
	arg := func(i int) string {
		if len(args) <= i {
			return ""
		}
		return strings.ToLower(args[i])
	}
	switch name {
	case "events", "raids", "coverage", "recentevents":
		login := arg(0)
		if len(login) == 4 && login[0] == '2' && (name == "events" || name == "raids") {
			yr = login
		} else {
			if login != "" && login != channel {
				return "Jaylen event data covers yourragegaming only."
			}
			yr = arg(1)
		}
	case "eventsearch":
		kind, yr = arg(0), arg(1)
		if !allowed(kind) {
			return "Choose raid, announcement, sub, resub or bits."
		}
	case "eventday":
		date = arg(0)
		if _, ok := parse(date, now); len(date) != 10 || !ok {
			return "Choose an indexed UTC date in YYYY-MM-DD format."
		}
		yr = date[:4]
	case "subevents", "giftvolume", "announcements":
		yr = arg(0)
	default:
		return "Unsupported Jaylen query."
	}
	if yr != "" {
		if _, ok := parse(yr, now); len(yr) != 4 || !ok {
			return "Choose an index year from 2024 through this year."
		}
	}
	if s.at.IsZero() || now.Before(s.at) || now.Sub(s.at) > ttl || yr != "" && yr != strconv.Itoa(s.sel.year) {
		if yr == "" {
			yr = strconv.Itoa(now.UTC().Year())
		}
		return "Refresh Jaylen events for " + yr + " in the dashboard."
	}
	prefix := fmt.Sprintf("Jaylen • %d", s.sel.year)
	if s.days == 0 {
		return prefix + " • no indexed coverage."
	}
	if s.through != "" {
		prefix += " • latest indexed day " + s.through
	}
	prefix += " • "
	switch name {
	case "coverage":
		return prefix + s.coverage
	case "events":
		return prefix + fmt.Sprintf("raids %s • announcements %s • subs %s • resubs %s • bits events %s", s.count("raid"), s.count("announcement"), s.count("sub"), s.count("resub"), s.count("bits"))
	case "eventsearch":
		return prefix + kind + " events " + s.count(kind)
	case "subevents":
		return prefix + "subs " + s.count("sub") + " • resubs " + s.count("resub")
	case "giftvolume":
		return prefix + "gifted subscriptions " + s.gifted
	case "recentevents":
		if s.sel.date != "" {
			prefix += s.sel.date + " • "
		}
		return prefix + s.pages[0].render()
	case "raids":
		return prefix + "raids • " + s.pages[1].render() + " • sizes unavailable"
	case "announcements":
		return prefix + "announcements • " + s.pages[2].render() + " • https://twitch-events.itsjaylen.com/?c=" + channel + "&year=" + strconv.Itoa(s.sel.year)
	case "eventday":
		if s.sel.date == date && s.pages[0].valid {
			if s.pages[0].total == 0 {
				if _, ok := s.dates[date]; !ok {
					return prefix + date + " • no confirmed coverage"
				}
			}
			return prefix + date + " • " + s.pages[0].render()
		}
		if result, ok := s.dates[date]; ok {
			return prefix + date + " • " + result
		}
		return prefix + "refresh Jaylen events for " + date + " to check this date."
	}
	return "No indexed results."
}

package preview

import (
	"fmt"
	"maps"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Titles are derived from opted-in simulator records. Losing the underlying
// records revokes eligibility. A title never grants privileges or currency.
type milestone struct {
	title, criterion, consent string
	goal, value               int64
}

func (m milestone) earned() bool { return m.consent == "" && m.value >= m.goal }
func (d *channelData) milestones(user string, now time.Time) []milestone {
	now = now.UTC()
	t := d.Activity.sum(user, now.AddDate(0, 0, -365).Format(time.DateOnly), now.Format(time.DateOnly))
	stats, cookies := "", ""
	if d.Activity.Days[user] == nil {
		stats = "stats"
	}
	if !d.Social.Cookies[user] {
		cookies = "cookies"
	}
	return []milestone{
		{"First Word", "message", stats, 1, int64(t.lines)},
		{"Cookie Giver", "cookie sent", cookies, 1, d.Social.sent(user)},
		{"Offliner", "offline days", stats, 3, int64(t.offlineDays)},
		{"Regular", "active days", stats, 5, int64(t.active)},
		{"Chatter", "messages", stats, 100, int64(t.lines)},
		{"Mainstay", "active days", stats, 30, int64(t.active)},
	}
}
func (d *channelData) unlocked(user string, now time.Time) []string {
	if _, ok := d.Social.Profiles[user]; !ok {
		return nil
	}
	var titles []string
	for _, m := range d.milestones(user, now) {
		if m.earned() {
			titles = append(titles, m.title)
		}
	}
	return titles
}
func (d *channelData) awards(user, name string, args []string, now time.Time) string {
	if !communityUser(user) {
		return "Choose a test profile."
	}
	if _, ok := d.Social.Profiles[user]; name != "milestones" && !ok {
		return "Use -optin profile to enable achievements."
	}
	if name == "progress" {
		title := strings.Join(strings.Fields(strings.Join(args, " ")), " ")
		for _, m := range d.milestones(user, now) {
			if !strings.EqualFold(m.title, title) {
				continue
			}
			if m.consent != "" {
				return "Use -optin " + m.consent + " to track " + m.title + "."
			}
			status := "In progress"
			if m.earned() {
				status = "Unlocked"
			}
			return fmt.Sprintf("%s • %s • %d/%d %s", m.title, status, min(m.value, m.goal), m.goal, m.criterion)
		}
		return "Choose a title from -milestones."
	}
	var list []string
	var label string
	switch name {
	case "milestones":
		label = "Local goals (activity over 366 UTC days)"
		for _, m := range d.milestones(user, now) {
			list = append(list, fmt.Sprintf("%s — %d %s", m.title, m.goal, m.criterion))
		}
	case "achievements":
		label = "Unlocked"
		list = d.unlocked(user, now)
		if len(list) == 0 {
			return "No achievements unlocked. Check -milestones."
		}
	default:
		return "Use -milestones, -achievements or -progress <title>."
	}
	const size = 3
	pages := (len(list) + size - 1) / size
	page := 1
	if len(args) > 0 {
		page, _ = strconv.Atoi(args[0])
	}
	if page < 1 || page > pages {
		return fmt.Sprintf("Choose a page from 1 to %d.", pages)
	}
	return fmt.Sprintf("%s %d/%d • %s", label, page, pages, strings.Join(list[(page-1)*size:min(page*size, len(list))], " • "))
}

func (d *channelData) badge(user, title string, now time.Time) string {
	p, ok := d.Social.Profiles[user]
	if !communityUser(user) || !ok {
		return "Use -optin profile first."
	}
	title = strings.Join(strings.Fields(title), " ")
	if strings.EqualFold(title, "clear") {
		p.Badge = ""
		d.Social.Profiles[user] = p
		return "Profile badge cleared."
	}
	for _, earned := range d.unlocked(user, now) {
		if strings.EqualFold(earned, title) {
			p.Badge = earned
			d.Social.Profiles[user] = p
			return "Profile updated • " + earned + "."
		}
	}
	return "Choose an earned title from -achievements or use -titlebadge clear."
}
func (d *channelData) validateBadges(now time.Time) {
	for user, p := range d.Social.Profiles {
		if p.Badge != "" && !slices.Contains(d.unlocked(user, now), p.Badge) {
			p.Badge = ""
			d.Social.Profiles[user] = p
		}
	}
}
func (d channelData) withCurrentBadges(now time.Time) channelData {
	d.Social.Profiles = maps.Clone(d.Social.Profiles)
	d.validateBadges(now)
	return d
}

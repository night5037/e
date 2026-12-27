package preview

import (
	"slices"
	"strings"
	"time"
)

// Alerts are local and per profile. Persist a small baseline of titles, never
// the underlying messages, counts or identity of a gift recipient.
type celebrations struct {
	Enabled map[string]bool
	Seen    map[string][]string
}

func (c *celebrations) configure(d *channelData, user string, on bool, now time.Time) string {
	if !validUser(user) {
		return "Choose a test profile."
	}
	if !on {
		c.forget(user)
		return "Milestone alerts disabled."
	}
	if _, ok := d.Social.Profiles[user]; !ok {
		return "Use ?optin profile before enabling milestone alerts."
	}
	if c.Enabled == nil {
		c.Enabled = map[string]bool{}
	}
	if c.Seen == nil {
		c.Seen = map[string][]string{}
	}
	if !c.Enabled[user] {
		c.Seen[user] = d.unlocked(user, now)
	}
	c.Enabled[user] = true
	return "Milestone alerts enabled for new local achievements."
}

func (c *celebrations) check(d *channelData, user string, now time.Time) string {
	if !validUser(user) || !c.Enabled[user] {
		return ""
	}
	if _, ok := d.Social.Profiles[user]; !ok {
		c.forget(user)
		return ""
	}
	if c.Seen == nil {
		c.Seen = map[string][]string{}
	}
	current := d.unlocked(user, now)
	var added []string
	for _, title := range current {
		if !slices.Contains(c.Seen[user], title) {
			added = append(added, title)
		}
	}
	// Drop a revoked title and don't replay a muted alert on the next message.
	c.Seen[user] = current
	if len(added) == 0 || d.People[user].Silent || d.Controls.Disabled[d.Controls.mode()+"/achievements"] {
		return ""
	}
	return "Milestone unlocked • " + strings.Join(added, ", ")
}
func (c *celebrations) forget(user string) {
	delete(c.Enabled, user)
	delete(c.Seen, user)
}
func (c *celebrations) export(user string) any {
	return map[string]any{"enabled": c.Enabled[user], "seen": slices.Clone(c.Seen[user])}
}

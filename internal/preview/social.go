package preview

import (
	"cmp"
	"fmt"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode/utf8"
)

// Profiles and virtual cookies have independent consent. Only the simulator's
// two identities can contribute, with at most 30 daily buckets per directed pair.
type socialState struct {
	Profiles map[string]communityProfile
	Cookies  map[string]bool
	Blocks   map[preferenceKey]featureMask
	Gifts    map[preferenceKey]giftCounts
}
type communityProfile struct {
	Banner, Favorite string
	Shared           bool
	Joined           string
	Bio              string
	Color            string
	Badge            string
}
type giftCounts struct {
	Total int64
	Last  time.Time
	Days  map[string]int64
}

const (
	socialProfiles featureMask = 1 << iota
	socialCookies
)

func (s *socialState) preference(user, name string, args []string, clock ...time.Time) (string, bool) {
	if len(args) == 0 || !communityUser(user) {
		return "", false
	}
	var mask featureMask
	switch strings.ToLower(args[len(args)-1]) {
	case "sharing":
		if name != "optin" && name != "optout" {
			return "Use -block @guest profile for individual blocks.", true
		}
		p, ok := s.Profiles[user]
		if !ok {
			return "Use -optin profile first.", true
		}
		p.Shared = name == "optin"
		s.Profiles[user] = p
		if p.Shared {
			return "Profile shared with unblocked test profiles.", true
		}
		return "Profile private. Your card was kept.", true
	case "profile", "profiles":
		mask = socialProfiles
	case "cookie", "cookies":
		mask = socialCookies
	case "all":
		mask = socialProfiles | socialCookies
	default:
		return "", false
	}
	// Let the regular preferences handler finish "all". Enabling general
	// features must never create a public card or allow virtual gifts.
	specific := mask != socialProfiles|socialCookies
	switch name {
	case "block", "unblock":
		if len(args) != 2 || !strings.HasPrefix(args[0], "@") {
			return "Choose the other test profile.", true
		}
		actor := strings.ToLower(args[0][1:])
		if !communityUser(actor) || actor == user {
			return "Choose the other test profile.", true
		}
		k := preferenceKey{target: user, actor: actor}
		if name == "block" {
			if s.Blocks == nil {
				s.Blocks = make(map[preferenceKey]featureMask)
			}
			s.Blocks[k] |= mask
			return "Blocked for the selected features.", specific
		}
		if left := s.Blocks[k] &^ mask; left != 0 {
			s.Blocks[k] = left
		} else {
			delete(s.Blocks, k)
		}
		return "Unblocked for the selected features.", specific
	case "optout":
		if mask&socialProfiles != 0 {
			delete(s.Profiles, user)
		}
		if mask&socialCookies != 0 {
			s.removeCookies(user)
		}
		return "Opted out. Associated social data removed.", specific
	case "optin":
		if !specific {
			return "", false
		}
		if mask == socialCookies {
			if s.Cookies == nil {
				s.Cookies = make(map[string]bool)
			}
			s.Cookies[user] = true
			return "Cookie gifts and visible totals enabled.", true
		}
		if s.Profiles == nil {
			s.Profiles = make(map[string]communityProfile)
		}
		if _, ok := s.Profiles[user]; !ok {
			now := time.Now()
			if len(clock) > 0 {
				now = clock[0]
			}
			s.Profiles[user] = communityProfile{Joined: now.UTC().Format(time.DateOnly)}
		}
		if s.Profiles[user].Shared {
			return "Shared profile enabled.", true
		}
		return "Private profile enabled. Use -optin sharing to share it.", true
	}
	return "", false
}

func (s *socialState) removeCookies(user string) {
	delete(s.Cookies, user)
	for k := range s.Gifts {
		if k.actor == user || k.target == user {
			delete(s.Gifts, k)
		}
	}
	for id, p := range s.Profiles {
		if p.Badge == "Cookie Giver" && s.sent(id) == 0 {
			p.Badge = ""
			s.Profiles[id] = p
		}
	}
}

func (s *socialState) forget(user string) {
	delete(s.Profiles, user)
	s.removeCookies(user)
	// Other users' own blocks must survive a reset of the blocked profile.
	for k := range s.Blocks {
		if k.target == user {
			delete(s.Blocks, k)
		}
	}
}

func (s *socialState) blocked(a, b string, mask featureMask) bool {
	return (s.Blocks[preferenceKey{target: a, actor: b}]|s.Blocks[preferenceKey{target: b, actor: a}])&mask != 0
}

func (s *socialState) sent(user string) int64 {
	var total int64
	for k, g := range s.Gifts {
		if k.actor == user {
			total += g.Total
		}
	}
	return total
}

var profileHex = regexp.MustCompile("^#[0-9A-Fa-f]{6}$")

func (s *socialState) command(user, name string, args []string, now time.Time) string {
	if !communityUser(user) {
		return "Choose a test profile."
	}
	arg := ""
	if len(args) > 0 {
		arg = strings.TrimSpace(args[0])
	}
	target := user
	if arg != "" {
		target = strings.ToLower(strings.TrimPrefix(arg, "@"))
	}
	switch name {
	case "cookie", "cookies", "cookiestats", "gifters", "cookiejar":
		return s.cookieCommand(user, name, arg, target, now.UTC())
	}
	p, ok := s.Profiles[user]
	if !ok {
		if name == "clearbio" {
			return "No public introduction."
		}
		return "Use -optin profile to enable a private profile."
	}
	switch name {
	case "profile":
		card, visible := s.Profiles[target]
		if !communityUser(target) || !visible || (user != target && !card.Shared) || s.blocked(user, target, socialProfiles) {
			return "No shared profile."
		}
		parts := []string{target, "joined " + card.Joined}
		if user == target {
			if card.Shared {
				parts = append(parts, "shared")
			} else {
				parts = append(parts, "private")
			}
		}
		for _, field := range []string{card.Badge, card.Color, card.Banner, card.Favorite, card.Bio} {
			if field != "" {
				parts = append(parts, field)
			}
		}
		return strings.Join(parts, " • ")
	case "joindate":
		return "Profile joined " + p.Joined + " UTC."
	case "bio":
		if arg == "" || utf8.RuneCountInString(arg) > 100 || !safeAwayNote(arg) {
			return "Use 1–100 plain characters without mentions or links."
		}
		p.Bio = arg
	case "clearbio":
		p.Bio = ""
	case "profilecolor":
		if !profileHex.MatchString(arg) {
			return "Use a color like #CC1122."
		}
		p.Color = strings.ToUpper(arg)
	case "titlebadge":
		if !strings.EqualFold(arg, "Cookie Giver") || s.sent(user) == 0 {
			return "Give a cookie to earn Cookie Giver."
		}
		p.Badge = "Cookie Giver"
	default:
		return "Unknown profile command."
	}
	s.Profiles[user] = p
	return "Profile updated."
}

func (s *socialState) cookieCommand(user, name, arg, target string, now time.Time) string {
	if name != "cookiejar" && !s.Cookies[user] {
		return "Use -optin cookies to enable gifts and visible totals."
	}
	if name == "cookie" || name == "cookies" {
		if !communityUser(target) || !s.Cookies[target] || s.blocked(user, target, socialCookies) {
			return "Cookies unavailable for this profile."
		}
	}
	switch name {
	case "cookie":
		if target == user {
			return "Choose the other test profile."
		}
		for k, g := range s.Gifts {
			if k.actor == user && now.Sub(g.Last) < time.Minute {
				return "Wait one minute between cookie gifts."
			}
		}
		if s.Gifts == nil {
			s.Gifts = make(map[preferenceKey]giftCounts)
		}
		key := preferenceKey{target: target, actor: user}
		g := s.Gifts[key]
		if g.Days == nil {
			g.Days = make(map[string]int64)
		}
		cutoff := now.AddDate(0, 0, -29).Format(time.DateOnly)
		for day := range g.Days {
			if day < cutoff {
				delete(g.Days, day)
			}
		}
		g.Days[now.Format(time.DateOnly)]++
		g.Total++
		g.Last = now
		s.Gifts[key] = g
		return "Gave one symbolic cookie to " + target + "."
	case "cookies", "cookiestats":
		if name == "cookiestats" {
			target = user
		}
		var received int64
		for k, g := range s.Gifts {
			if k.target == target {
				received += g.Total
			}
		}
		if name == "cookies" {
			return fmt.Sprintf("%s received %d cookies.", target, received)
		}
		return fmt.Sprintf("Cookies sent %d • received %d.", s.sent(user), received)
	}
	period := strings.ToLower(arg)
	if period == "" {
		period = "all"
	}
	days, ok := map[string]int{"all": 0, "1d": 1, "7d": 7, "30d": 30}[period]
	if !ok {
		return "Choose 1d, 7d, 30d or all."
	}
	today := now.Format(time.DateOnly)
	start := now.AddDate(0, 0, 1-days).Format(time.DateOnly)
	var total int64
	counts := map[string]int64{}
	for k, g := range s.Gifts {
		if !s.Cookies[k.actor] || !s.Cookies[k.target] || s.blocked(user, k.actor, socialCookies) || s.blocked(user, k.target, socialCookies) {
			continue
		}
		n := g.Total
		if days != 0 {
			n = 0
			for d, c := range g.Days {
				if start <= d && d <= today {
					n += c
				}
			}
		}
		if n > 0 {
			counts[k.actor] += n
			total += n
		}
	}
	if name == "cookiejar" {
		return fmt.Sprintf("Cookie jar (%s) • %d gifts.", period, total)
	}
	var users []string
	for id := range counts {
		users = append(users, id)
	}
	if len(users) == 0 {
		return "No visible gifts for this period."
	}
	slices.SortFunc(users, func(a, b string) int { return cmp.Or(cmp.Compare(counts[b], counts[a]), cmp.Compare(a, b)) })
	lines := []string{"Cookie gifters (" + period + ")"}
	for _, id := range users {
		lines = append(lines, fmt.Sprintf("%s %d", id, counts[id]))
	}
	return strings.Join(lines, " • ")
}

// export leaves out peer identities and any settings belonging to other users.
func (s *socialState) export(user string) any {
	p, enabled := s.Profiles[user]
	var received int64
	for k, g := range s.Gifts {
		if k.target == user {
			received += g.Total
		}
	}
	profileBlocks, cookieBlocks := 0, 0
	for k, m := range s.Blocks {
		if k.target != user {
			continue
		}
		if m&socialProfiles != 0 {
			profileBlocks++
		}
		if m&socialCookies != 0 {
			cookieBlocks++
		}
	}
	return map[string]any{"profileEnabled": enabled, "profile": p, "cookiesEnabled": s.Cookies[user], "sent": s.sent(user), "received": received, "profileBlocks": profileBlocks, "cookieBlocks": cookieBlocks}
}

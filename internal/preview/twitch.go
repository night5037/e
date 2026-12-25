package preview

import (
	"regexp"
	"strings"
	"time"
)

// Restrict the variable part of a Twitch URL to a single login, even when
// called outside the normal parser. Generating a link never checks its target.
var twitchLogin = regexp.MustCompile(`^[A-Za-z0-9_]{1,25}$`)

func twitchUtility(_ string, name string, args []string, _ time.Time) string {
	login := Channel
	if len(args) > 1 || len(args) == 1 && !twitchLogin.MatchString(args[0]) {
		return "Use one Twitch login without @ or a URL."
	}
	if len(args) == 1 {
		login = strings.ToLower(args[0])
	}
	base := "https://www.twitch.tv/" + login
	switch name {
	case "channel":
		return base
	case "schedule":
		return base + "/schedule"
	case "vods":
		return base + "/videos?filter=archives&sort=time"
	case "channelid":
		if login == Channel {
			return Channel + " • " + BroadcasterID
		}
		return "Only the configured channel ID is available offline."
	}
	return ""
}

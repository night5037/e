package live

import (
	"context"
	"strings"
	"time"

	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/preview"
	"github.com/night5037/e/internal/weather"
)

const PublicNames = "time timeconvert until weekday channel schedule channelid vods privacy changelog"

func publicAnswer(ctx context.Context, r command.Request) (string, error) {
	if err := ctx.Err(); err != nil {
		return "", err
	}
	if r.Command.Access != "Anyone" || r.Command.Mode != "Both" {
		return "", command.ErrDisabled
	}
	switch r.Command.Name {
	case "time", "timeconvert", "until", "weekday":
		// These four lookups use embedded time zones and never fetch forecasts.
		return weather.New().Lookup(r.Command.Name, r.Args, time.Now()), nil
	case "privacy":
		return "Twitch replies are public. Profiles and recorded stats are public by default. Daily counts, blocks, opt-outs and cookie balances survive restarts. Timers reset on restart. Use -optout all or -forgetme. Never share secrets.", nil
	case "changelog":
		return "RageGPT release notes • https://github.com/night5037/e/blob/main/CHANGELOG.md", nil
	case "channel", "schedule", "channelid", "vods":
		// Never advertise arbitrary viewer-supplied channels in chat.
		login, id := preview.Channel, preview.BroadcasterID
		const hint = "Choose " + preview.Channel + " or ragegpt."
		if len(r.Args) > 1 {
			return hint, nil
		}
		if len(r.Args) == 1 {
			switch strings.ToLower(r.Args[0]) {
			case "ragegpt":
				login, id = "ragegpt", senderID
			case preview.Channel:
			default:
				return hint, nil
			}
		}
		url := "https://www.twitch.tv/" + login
		switch r.Command.Name {
		case "channelid":
			return login + " • " + id, nil
		case "schedule":
			url += "/schedule"
		case "vods":
			url += "/videos?filter=archives&sort=time"
		}
		return url, nil
	}
	return "", command.ErrDisabled
}

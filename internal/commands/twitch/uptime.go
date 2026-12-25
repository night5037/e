package twitch

import "github.com/night5037/e/internal/commands/api"

type Uptime struct{}

func (Uptime) Spec() api.Spec {
	return api.Spec{
		Number: 72, Category: api.CategoryTwitch,
		Name: "uptime", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show elapsed time since the broadcast began.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Uptime) Execute(c api.Context) (string, string) {
	return c.Twitch()
}

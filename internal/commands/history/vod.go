package history

import "github.com/night5037/e/internal/commands/api"

type VOD struct{}

func (VOD) Spec() api.Spec {
	return api.Spec{
		Number: 93, Category: api.CategoryStreamHistory,
		Name: "vod", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Link the latest available public Twitch archive.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (VOD) Execute(c api.Context) (string, string) {
	return c.History(), ""
}

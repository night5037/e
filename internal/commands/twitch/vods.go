package twitch

import "github.com/night5037/e/internal/commands/api"

type VODs struct{}

func (VODs) Spec() api.Spec {
	return api.Spec{
		Number: 94, Category: api.CategoryStreamHistory,
		Name: "vods", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Link to the public past broadcasts directory.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (VODs) Execute(c api.Context) (string, string) {
	return c.Twitch()
}

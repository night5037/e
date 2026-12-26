package emotes

import "github.com/night5037/e/internal/commands/api"

type ECount struct{}

func (ECount) Spec() api.Spec {
	return api.Spec{
		Number: 125, Category: api.CategoryEmotes,
		Name: "ecount", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Count distinct active emote codes across providers.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (ECount) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}

package emotes

import "github.com/night5037/e/internal/commands/api"

type Emotes struct{}

func (Emotes) Spec() api.Spec {
	return api.Spec{
		Number: 124, Category: api.CategoryEmotes,
		Name: "emotes", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List representative channel emotes across providers.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (Emotes) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}

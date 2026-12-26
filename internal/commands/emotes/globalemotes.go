package emotes

import "github.com/night5037/e/internal/commands/api"

type GlobalEmotes struct{}

func (GlobalEmotes) Spec() api.Spec {
	return api.Spec{
		Number: 135, Category: api.CategoryEmotes,
		Name: "globalemotes", Aliases: []string{},
		Pattern: "<provider>",
		Purpose: "Count available global emotes for a supported provider.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (GlobalEmotes) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}

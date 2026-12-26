package emotes

import "github.com/night5037/e/internal/commands/api"

type EmoteSearch struct{}

func (EmoteSearch) Spec() api.Spec {
	return api.Spec{
		Number: 126, Category: api.CategoryEmotes,
		Name: "emotesearch", Aliases: []string{},
		Pattern: "<fragment>",
		Purpose: "Find up to five active codes matching a substring.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (EmoteSearch) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}

package emotes

import "github.com/night5037/e/internal/commands/api"

type EmoteOfTheDay struct{}

func (EmoteOfTheDay) Spec() api.Spec {
	return api.Spec{
		Number: 134, Category: api.CategoryEmotes,
		Name: "emoteoftheday", Aliases: []string{"eotd"},
		Pattern: "",
		Purpose: "Select a stable daily feature from the active channel set.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (EmoteOfTheDay) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}

package emotes

import "github.com/night5037/e/internal/commands/api"

type EmoteID struct{}

func (EmoteID) Spec() api.Spec {
	return api.Spec{
		Number: 127, Category: api.CategoryEmotes,
		Name: "emoteid", Aliases: []string{},
		Pattern: "<code>",
		Purpose: "Show provider-specific IDs for an active code.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (EmoteID) Execute(c api.Context) (string, string) {
	return c.Emote(), ""
}

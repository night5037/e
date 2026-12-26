package emotes

import "github.com/night5037/e/internal/commands/api"

type Emote struct{}

func (Emote) Spec() api.Spec {
	return api.Spec{
		Number: 118, Category: api.CategoryEmotes,
		Name: "emote", Aliases: []string{},
		Pattern: "<code>",
		Purpose: "Resolve an active emote by exact case-sensitive name.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (Emote) Execute(c api.Context) (string, string) {
	return c.Emote(), ""
}

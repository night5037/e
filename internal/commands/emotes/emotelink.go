package emotes

import "github.com/night5037/e/internal/commands/api"

type EmoteLink struct{}

func (EmoteLink) Spec() api.Spec {
	return api.Spec{
		Number: 128, Category: api.CategoryEmotes,
		Name: "emotelink", Aliases: []string{},
		Pattern: "<code>",
		Purpose: "Link to a public provider page or official CDN asset.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (EmoteLink) Execute(c api.Context) (string, string) {
	return c.Emote(), ""
}

package emotes

import "github.com/night5037/e/internal/commands/api"

type SevenTV struct{}

func (SevenTV) Spec() api.Spec {
	return api.Spec{
		Number: 120, Category: api.CategoryEmotes,
		Name: "seventv", Aliases: []string{"7tv"},
		Pattern: "[channel]",
		Purpose: "Link to the channel's public 7TV profile.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (SevenTV) Execute(c api.Context) (string, string) {
	return c.SevenTV(), ""
}

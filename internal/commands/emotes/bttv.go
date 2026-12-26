package emotes

import "github.com/night5037/e/internal/commands/api"

type BetterTV struct{}

func (BetterTV) Spec() api.Spec {
	return api.Spec{
		Number: 121, Category: api.CategoryEmotes,
		Name: "bttv", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Count channel and shared BetterTTV emotes separately.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (BetterTV) Execute(c api.Context) (string, string) {
	return c.BetterTV(), ""
}

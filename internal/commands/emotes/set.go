package emotes

import "github.com/night5037/e/internal/commands/api"

type Set struct{}

func (Set) Spec() api.Spec {
	return api.Spec{
		Number: 119, Category: api.CategoryEmotes,
		Name: "set", Aliases: []string{"emoteset"},
		Pattern: "[channel]",
		Purpose: "Count entries in the selected 7TV set.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (Set) Execute(c api.Context) (string, string) {
	return c.SevenTV(), ""
}

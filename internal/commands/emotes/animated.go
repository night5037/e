package emotes

import "github.com/night5037/e/internal/commands/api"

type Animated struct{}

func (Animated) Spec() api.Spec {
	return api.Spec{
		Number: 129, Category: api.CategoryEmotes,
		Name: "animated", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List active channel codes confirmed to support animation.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (Animated) Execute(c api.Context) (string, string) {
	return c.CatalogEmotes(), ""
}

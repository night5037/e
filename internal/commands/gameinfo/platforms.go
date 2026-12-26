package gameinfo

import "github.com/night5037/e/internal/commands/api"

type Platforms struct{}

func (Platforms) Spec() api.Spec {
	return api.Spec{
		Number: 185, Category: api.CategoryGaming,
		Name: "platforms", Aliases: []string{},
		Pattern: "<title>",
		Purpose: "List supported game platforms.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Platforms) Execute(c api.Context) (string, string) {
	return c.GameInfo(), ""
}

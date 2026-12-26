package gameinfo

import "github.com/night5037/e/internal/commands/api"

type Release struct{}

func (Release) Spec() api.Spec {
	return api.Spec{
		Number: 186, Category: api.CategoryGaming,
		Name: "release", Aliases: []string{},
		Pattern: "<title> [platform]",
		Purpose: "Look up a game release date.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Release) Execute(c api.Context) (string, string) {
	return c.GameInfo(), ""
}

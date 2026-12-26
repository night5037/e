package gameinfo

import "github.com/night5037/e/internal/commands/api"

type GameInfo struct{}

func (GameInfo) Spec() api.Spec {
	return api.Spec{
		Number: 184, Category: api.CategoryGaming,
		Name: "gameinfo", Aliases: []string{},
		Pattern: "<title>",
		Purpose: "Find a video game and its genre.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (GameInfo) Execute(c api.Context) (string, string) {
	return c.GameInfo(), ""
}

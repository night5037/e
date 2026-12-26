package gameinfo

import "github.com/night5037/e/internal/commands/api"

type SteamPlayers struct{}

func (SteamPlayers) Spec() api.Spec {
	return api.Spec{
		Number: 188, Category: api.CategoryGaming,
		Name: "steamplayers", Aliases: []string{},
		Pattern: "<appid>",
		Purpose: "Show a Steam game\u2019s current concurrent player count.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 20,
	}
}

func (SteamPlayers) Execute(c api.Context) (string, string) {
	return c.GameInfo(), ""
}

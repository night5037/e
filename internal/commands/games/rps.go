package games

import "github.com/night5037/e/internal/commands/api"

type Rps struct{}

func (Rps) Spec() api.Spec {
	return api.Spec{
		Number: 240, Category: api.CategoryGames, Name: "rps", Aliases: []string{},
		Pattern: "<move>", Purpose: "Play rock paper scissors against the bot.", Mode: api.Offline, Access: api.Anyone, GlobalSeconds: 5, UserSeconds: 12,
	}
}
func (Rps) Execute(c api.Context) (string, string) { return c.Games(), "" }

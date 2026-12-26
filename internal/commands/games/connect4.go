package games

import "github.com/night5037/e/internal/commands/api"

type ConnectFour struct{}

func (ConnectFour) Spec() api.Spec {
	return api.Spec{
		Number: 234, Category: api.CategoryGames,
		Name: "connect4", Aliases: []string{},
		Pattern: "",
		Purpose: "Open a four-in-a-row board.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (ConnectFour) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}

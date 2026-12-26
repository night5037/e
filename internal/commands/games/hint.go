package games

import "github.com/night5037/e/internal/commands/api"

type Hint struct{}

func (Hint) Spec() api.Spec {
	return api.Spec{
		Number: 218, Category: api.CategoryGames,
		Name: "hint", Aliases: []string{},
		Pattern: "",
		Purpose: "Reveal the next clue.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Hint) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}

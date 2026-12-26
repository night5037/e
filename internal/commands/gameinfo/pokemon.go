package gameinfo

import "github.com/night5037/e/internal/commands/api"

type Pokemon struct{}

func (Pokemon) Spec() api.Spec {
	return api.Spec{
		Number: 189, Category: api.CategoryGaming,
		Name: "pokemon", Aliases: []string{"dex"},
		Pattern: "<name-or-number>",
		Purpose: "Find a Pok\u00e9mon and its types.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Pokemon) Execute(c api.Context) (string, string) {
	return c.GameInfo(), ""
}

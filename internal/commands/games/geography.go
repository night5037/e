package games

import "github.com/night5037/e/internal/commands/api"

type Geography struct{}

func (Geography) Spec() api.Spec {
	return api.Spec{
		Number: 228, Category: api.CategoryGames,
		Name: "geography", Aliases: []string{},
		Pattern: "",
		Purpose: "Start a geography challenge.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Geography) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}

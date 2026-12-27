package games

import "github.com/night5037/e/internal/commands/api"

type Choose struct{}

func (Choose) Spec() api.Spec {
	return api.Spec{
		Number: 241, Category: api.CategoryGames, Name: "choose", Aliases: []string{"pick"},
		Pattern: "<choices separated by commas>", Purpose: "Select one supplied option.", Mode: api.Offline, Access: api.Anyone, GlobalSeconds: 5, UserSeconds: 12,
	}
}
func (Choose) Execute(c api.Context) (string, string) { return c.Games(), "" }

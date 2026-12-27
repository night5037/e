package games

import "github.com/night5037/e/internal/commands/api"

type Wouldyourather struct{}

func (Wouldyourather) Spec() api.Spec {
	return api.Spec{
		Number: 242, Category: api.CategoryGames, Name: "wouldyourather", Aliases: []string{"wyr"},
		Pattern: "", Purpose: "Open a two-choice prompt.", Mode: api.Offline, Access: api.Anyone, GlobalSeconds: 5, UserSeconds: 12,
	}
}
func (Wouldyourather) Execute(c api.Context) (string, string) { return c.Games(), "" }

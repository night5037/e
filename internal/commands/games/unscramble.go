package games

import "github.com/night5037/e/internal/commands/api"

type Unscramble struct{}

func (Unscramble) Spec() api.Spec {
	return api.Spec{
		Number: 225, Category: api.CategoryGames,
		Name: "unscramble", Aliases: []string{},
		Pattern: "",
		Purpose: "Start an anagram.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (Unscramble) Execute(c api.Context) (string, string) {
	return c.Games(), ""
}

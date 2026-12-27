package archive

import "github.com/night5037/e/internal/commands/api"

type YRGTrivia struct{}

func (YRGTrivia) Spec() api.Spec {
	return api.Spec{
		Number: 216, Category: api.CategoryGames,
		Name: "yrgtrivia", Aliases: []string{"ogcheck"},
		Pattern: "[era]",
		Purpose: "Start sourced YRG trivia.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 12,
	}
}

func (YRGTrivia) Execute(c api.Context) (string, string) {
	return c.Quiz(), ""
}

package history

import "github.com/night5037/e/internal/commands/api"

type LastPlayed struct{}

func (LastPlayed) Spec() api.Spec {
	return api.Spec{
		Number: 97, Category: api.CategoryStreamHistory,
		Name: "lastplayed", Aliases: []string{},
		Pattern: "<category>",
		Purpose: "Find the latest appearance of a category in 30 days of records.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (LastPlayed) Execute(c api.Context) (string, string) {
	return c.History(), ""
}

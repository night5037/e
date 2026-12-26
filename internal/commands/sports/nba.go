package sports

import "github.com/night5037/e/internal/commands/api"

type NBA struct{}

func (NBA) Spec() api.Spec {
	return api.Spec{
		Number: 152, Category: api.CategorySports,
		Name: "nba", Aliases: []string{},
		Pattern: "[team] [date]",
		Purpose: "Get NBA scores or scheduled tipoffs for the selected day.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 30,
	}
}

func (NBA) Execute(c api.Context) (string, string) {
	return c.NBA(), ""
}

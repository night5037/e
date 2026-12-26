package history

import "github.com/night5037/e/internal/commands/api"

type StreamHistory struct{}

func (StreamHistory) Spec() api.Spec {
	return api.Spec{
		Number: 95, Category: api.CategoryStreamHistory,
		Name: "streamhistory", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List dates and durations for three completed streams.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (StreamHistory) Execute(c api.Context) (string, string) {
	return c.History(), ""
}

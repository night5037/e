package events

import "github.com/night5037/e/internal/commands/api"

type Events struct{}

func (Events) Spec() api.Spec {
	return api.Spec{
		Number: 106, Category: api.CategoryEvents,
		Name: "events", Aliases: []string{},
		Pattern: "[channel] [year]",
		Purpose: "Summarize indexed event counts by category.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (Events) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

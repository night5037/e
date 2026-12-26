package events

import "github.com/night5037/e/internal/commands/api"

type Raids struct{}

func (Raids) Spec() api.Spec {
	return api.Spec{
		Number: 114, Category: api.CategoryEvents,
		Name: "raids", Aliases: []string{},
		Pattern: "[channel] [year]",
		Purpose: "Show recent incoming raid dates and sizes where available.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (Raids) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

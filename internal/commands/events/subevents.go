package events

import "github.com/night5037/e/internal/commands/api"

type SubEvents struct{}

func (SubEvents) Spec() api.Spec {
	return api.Spec{
		Number: 113, Category: api.CategoryEvents,
		Name: "subevents", Aliases: []string{},
		Pattern: "[year]",
		Purpose: "Separate new sub events and resub events in the index.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (SubEvents) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

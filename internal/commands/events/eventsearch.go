package events

import "github.com/night5037/e/internal/commands/api"

type EventSearch struct{}

func (EventSearch) Spec() api.Spec {
	return api.Spec{
		Number: 108, Category: api.CategoryEvents,
		Name: "eventsearch", Aliases: []string{},
		Pattern: "<type> [year]",
		Purpose: "Count indexed events of a public type for the channel.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (EventSearch) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

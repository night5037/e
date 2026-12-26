package events

import "github.com/night5037/e/internal/commands/api"

type EventDay struct{}

func (EventDay) Spec() api.Spec {
	return api.Spec{
		Number: 109, Category: api.CategoryEvents,
		Name: "eventday", Aliases: []string{},
		Pattern: "<date>",
		Purpose: "Summarize public events recorded on a calendar date.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (EventDay) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

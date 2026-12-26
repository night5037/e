package events

import "github.com/night5037/e/internal/commands/api"

type Announcements struct{}

func (Announcements) Spec() api.Spec {
	return api.Spec{
		Number: 115, Category: api.CategoryEvents,
		Name: "announcements", Aliases: []string{},
		Pattern: "[year]",
		Purpose: "Show recent announcement dates and link to the event index.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (Announcements) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

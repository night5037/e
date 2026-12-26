package events

import "github.com/night5037/e/internal/commands/api"

type RecentEvents struct{}

func (RecentEvents) Spec() api.Spec {
	return api.Spec{
		Number: 107, Category: api.CategoryEvents,
		Name: "recentevents", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "List the three latest indexed public event types and times.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 12, UserSeconds: 40,
	}
}

func (RecentEvents) Execute(c api.Context) (string, string) {
	return c.Events(), ""
}

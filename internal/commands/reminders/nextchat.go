package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type NextChat struct{}

func (NextChat) Spec() api.Spec {
	return api.Spec{
		Number: 24, Category: api.CategoryReminders,
		Name: "nextchat", Aliases: []string{},
		Pattern: "<@user> <note>",
		Purpose: "Queue a notice for a consenting user's next chat here.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 5, UserSeconds: 60,
	}
}

func (NextChat) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}

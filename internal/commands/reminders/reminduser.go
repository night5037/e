package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type RemindUser struct{}

func (RemindUser) Spec() api.Spec {
	return api.Spec{
		Number: 23, Category: api.CategoryReminders,
		Name: "reminduser", Aliases: []string{},
		Pattern: "<@user> <duration> <note>",
		Purpose: "Schedule a reminder for a consenting recipient.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 5, UserSeconds: 60,
	}
}

func (RemindUser) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}

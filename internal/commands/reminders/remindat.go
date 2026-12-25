package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type RemindAt struct{}

func (RemindAt) Spec() api.Spec {
	return api.Spec{
		Number: 19, Category: api.CategoryReminders,
		Name: "remindat", Aliases: []string{},
		Pattern: "<date> <time> <note>",
		Purpose: "Schedule a one-time local reminder.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (RemindAt) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}

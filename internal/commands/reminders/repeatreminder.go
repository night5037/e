package reminders

import (
	"github.com/night5037/e/internal/commands/api"
)

type RepeatReminder struct{}

func (RepeatReminder) Spec() api.Spec {
	return api.Spec{
		Number: 22, Category: api.CategoryReminders,
		Name: "repeatreminder", Aliases: []string{},
		Pattern: "<interval> <count> <note>",
		Purpose: "Schedule up to seven daily or weekly notices.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 30,
	}
}

func (RepeatReminder) Execute(c api.Context) (string, string) {
	return c.Timer(true)
}

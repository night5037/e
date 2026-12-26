package polls

import "github.com/night5037/e/internal/commands/api"

type PollStatus struct{}

func (PollStatus) Spec() api.Spec {
	return api.Spec{
		Number: 65, Category: api.CategoryPolls,
		Name: "pollstatus", Aliases: []string{},
		Pattern: "",
		Purpose: "Show the current choices and time remaining.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (PollStatus) Execute(c api.Context) (string, string) {
	return c.Polls(), ""
}

package polls

import "github.com/night5037/e/internal/commands/api"

type EndPoll struct{}

func (EndPoll) Spec() api.Spec {
	return api.Spec{
		Number: 66, Category: api.CategoryPolls,
		Name: "endpoll", Aliases: []string{},
		Pattern: "",
		Purpose: "Close the open poll early and publish aggregate totals.",
		Mode:    api.Offline, Access: api.Owner,
		GlobalSeconds: 3, UserSeconds: 10,
	}
}

func (EndPoll) Execute(c api.Context) (string, string) {
	return c.Polls(), ""
}

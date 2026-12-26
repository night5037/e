package polls

import "github.com/night5037/e/internal/commands/api"

type Poll struct{}

func (Poll) Spec() api.Spec {
	return api.Spec{
		Number: 63, Category: api.CategoryPolls,
		Name: "poll", Aliases: []string{},
		Pattern: "<question> <choice1> <choice2>",
		Purpose: "Open a five-minute poll using quoted text for multiword entries.",
		Mode:    api.Offline, Access: api.Owner,
		GlobalSeconds: 10, UserSeconds: 60,
	}
}

func (Poll) Execute(c api.Context) (string, string) {
	return c.Polls(), ""
}

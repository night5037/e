package polls

import "github.com/night5037/e/internal/commands/api"

type PollResults struct{}

func (PollResults) Spec() api.Spec {
	return api.Spec{
		Number: 67, Category: api.CategoryPolls,
		Name: "pollresults", Aliases: []string{},
		Pattern: "",
		Purpose: "Show totals from the last completed poll.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (PollResults) Execute(c api.Context) (string, string) {
	return c.Polls(), ""
}

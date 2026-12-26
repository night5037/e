package polls

import "github.com/night5037/e/internal/commands/api"

type Vote struct{}

func (Vote) Spec() api.Spec {
	return api.Spec{
		Number: 64, Category: api.CategoryPolls,
		Name: "vote", Aliases: []string{},
		Pattern: "<option>",
		Purpose: "Select or update your vote in the open poll.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 0, UserSeconds: 3,
	}
}

func (Vote) Execute(c api.Context) (string, string) {
	return c.Polls(), ""
}

package community

import "github.com/night5037/e/internal/commands/api"

type Suggest struct{}

func (Suggest) Spec() api.Spec {
	return api.Spec{
		Number: 68, Category: api.CategoryCommunity,
		Name: "suggest", Aliases: []string{},
		Pattern: "<idea>",
		Purpose: "Send a public idea to the bot owner's review queue.",
		Mode:    api.Offline, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 120,
	}
}

func (Suggest) Execute(c api.Context) (string, string) {
	return c.Ideas(), ""
}

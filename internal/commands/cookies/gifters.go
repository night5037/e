package cookies

import "github.com/night5037/e/internal/commands/api"

type Gifters struct{}

func (Gifters) Spec() api.Spec {
	return api.Spec{
		Number: 58, Category: api.CategoryCookies,
		Name: "gifters", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Rank virtual cookie senders.",
		Mode:    api.Offline, Access: api.OptIn,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Gifters) Execute(c api.Context) (string, string) {
	return c.Social()
}

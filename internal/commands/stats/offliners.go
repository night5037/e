package stats

import "github.com/night5037/e/internal/commands/api"

type Offliners struct{}

func (Offliners) Spec() api.Spec {
	return api.Spec{
		Number: 49, Category: api.CategoryStats,
		Name: "offliners", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Show leading offline participants by active days.",
		Mode:    api.Offline, Access: api.OptIn,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (Offliners) Execute(c api.Context) (string, string) {
	return c.Stats(), ""
}

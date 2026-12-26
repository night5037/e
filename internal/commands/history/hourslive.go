package history

import "github.com/night5037/e/internal/commands/api"

type HoursLive struct{}

func (HoursLive) Spec() api.Spec {
	return api.Spec{
		Number: 99, Category: api.CategoryStreamHistory,
		Name: "hourslive", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Total broadcast hours over a supported period.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (HoursLive) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}

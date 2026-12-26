package history

import "github.com/night5037/e/internal/commands/api"

type StreamCount struct{}

func (StreamCount) Spec() api.Spec {
	return api.Spec{
		Number: 101, Category: api.CategoryStreamHistory,
		Name: "streamcount", Aliases: []string{},
		Pattern: "[period]",
		Purpose: "Count completed broadcasts in the requested window.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (StreamCount) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}

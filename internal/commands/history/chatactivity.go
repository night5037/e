package history

import "github.com/night5037/e/internal/commands/api"

type ChatActivity struct{}

func (ChatActivity) Spec() api.Spec {
	return api.Spec{
		Number: 102, Category: api.CategoryStreamHistory,
		Name: "chatactivity", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show the latest available stream chat rate.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 10, UserSeconds: 30,
	}
}

func (ChatActivity) Execute(c api.Context) (string, string) {
	return c.Aggregate(), ""
}

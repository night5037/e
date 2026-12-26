package emotes

import "github.com/night5037/e/internal/commands/api"

type RemovedEmotes struct{}

func (RemovedEmotes) Spec() api.Spec {
	return api.Spec{
		Number: 132, Category: api.CategoryEmotes,
		Name: "removedemotes", Aliases: []string{},
		Pattern: "[channel]",
		Purpose: "Show recently observed removals from the active 7TV set.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 6, UserSeconds: 20,
	}
}

func (RemovedEmotes) Execute(c api.Context) (string, string) {
	return c.SevenTV(), ""
}

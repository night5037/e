package archive

import "github.com/night5037/e/internal/commands/api"

type Pit struct{}

func (Pit) Spec() api.Spec {
	return api.Spec{
		Number: 203, Category: api.CategoryYRG,
		Name: "pit", Aliases: []string{},
		Pattern: "[dog]",
		Purpose: "Share a verified dog story.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Pit) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}

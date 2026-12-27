package archive

import "github.com/night5037/e/internal/commands/api"

type ThisDay struct{}

func (ThisDay) Spec() api.Spec {
	return api.Spec{
		Number: 208, Category: api.CategoryYRG,
		Name: "thisday", Aliases: []string{},
		Pattern: "[MM-DD]",
		Purpose: "Find uploads published on a calendar date.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (ThisDay) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}

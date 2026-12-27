package archive

import "github.com/night5037/e/internal/commands/api"

type Era struct{}

func (Era) Spec() api.Spec {
	return api.Spec{
		Number: 209, Category: api.CategoryYRG,
		Name: "era", Aliases: []string{},
		Pattern: "<year>",
		Purpose: "Summarize an archive year.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Era) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}

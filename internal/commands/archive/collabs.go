package archive

import "github.com/night5037/e/internal/commands/api"

type Collabs struct{}

func (Collabs) Spec() api.Spec {
	return api.Spec{
		Number: 210, Category: api.CategoryYRG,
		Name: "collabs", Aliases: []string{},
		Pattern: "<name>",
		Purpose: "Find public appearances.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (Collabs) Execute(c api.Context) (string, string) {
	return c.Archive(), ""
}

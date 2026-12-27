package archive

import "github.com/night5037/e/internal/commands/api"

type Vaulted struct{}

func (Vaulted) Spec() api.Spec {
	return api.Spec{
		Number: 205, Category: api.CategoryYRG, Name: "vaulted", Aliases: []string{},
		Pattern: "[phrase]", Purpose: "Explain a public running bit.", Mode: api.Both, Access: api.Anyone, GlobalSeconds: 5, UserSeconds: 15,
	}
}
func (Vaulted) Execute(c api.Context) (string, string) { return c.Archive(), "" }

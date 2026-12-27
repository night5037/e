package archive

import "github.com/night5037/e/internal/commands/api"

type Iceberg struct{}

func (Iceberg) Spec() api.Spec {
	return api.Spec{
		Number: 204, Category: api.CategoryYRG, Name: "iceberg", Aliases: []string{},
		Pattern: "[topic]", Purpose: "Explore a sourced iceberg clue or level.", Mode: api.Both, Access: api.Anyone, GlobalSeconds: 5, UserSeconds: 15,
	}
}
func (Iceberg) Execute(c api.Context) (string, string) { return c.Archive(), "" }

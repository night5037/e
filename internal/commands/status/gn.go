package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type Goodnight struct{}

func (Goodnight) Spec() api.Spec {
	return api.Spec{
		Number: 4, Category: api.CategoryStatus,
		Name: "gn", Aliases: []string{"goodnight"},
		Pattern: "[note]",
		Purpose: "Set a goodnight status until your next ordinary message.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 5,
	}
}

func (Goodnight) Execute(c api.Context) (string, string) {
	return c.Away.Set(c.User, "gn", c.Arg(0), c.Now), ""
}

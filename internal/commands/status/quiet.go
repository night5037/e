package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type Quiet struct{}

func (Quiet) Spec() api.Spec {
	return api.Spec{
		Number: 17, Category: api.CategoryStatus,
		Name: "quiet", Aliases: []string{},
		Pattern: "<duration>",
		Purpose: "Temporarily mute bot mentions aimed at you.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 5,
	}
}

func (Quiet) Execute(c api.Context) (string, string) {
	return c.Away.Quiet(c.User, c.Arg(0), c.Now), ""
}

package status

import (
	"github.com/night5037/e/internal/commands/api"
)

type RestoreAFK struct{}

func (RestoreAFK) Spec() api.Spec {
	return api.Spec{
		Number: 5, Category: api.CategoryStatus,
		Name: "rafk", Aliases: []string{},
		Pattern: "",
		Purpose: "Restore the last status within 60 seconds of accidental return.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 1, UserSeconds: 3,
	}
}

func (RestoreAFK) Execute(c api.Context) (string, string) {
	return c.Away.Set(c.User, "rafk", c.Arg(0), c.Now), ""
}

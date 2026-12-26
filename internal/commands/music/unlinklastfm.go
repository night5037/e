package music

import "github.com/night5037/e/internal/commands/api"

type UnlinkLastFM struct{}

func (UnlinkLastFM) Spec() api.Spec {
	return api.Spec{
		Number: 149, Category: api.CategoryMusic,
		Name: "unlinklastfm", Aliases: []string{"unlinkfm"},
		Pattern: "",
		Purpose: "Remove your music link and cached rankings.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 30,
	}
}

func (UnlinkLastFM) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}

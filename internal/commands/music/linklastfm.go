package music

import "github.com/night5037/e/internal/commands/api"

type LinkLastFM struct{}

func (LinkLastFM) Spec() api.Spec {
	return api.Spec{
		Number: 148, Category: api.CategoryMusic,
		Name: "linklastfm", Aliases: []string{"linkfm"},
		Pattern: "",
		Purpose: "Start linking your Last.fm profile through the dashboard.",
		Mode:    api.Both, Access: api.Self,
		GlobalSeconds: 3, UserSeconds: 30,
	}
}

func (LinkLastFM) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}

package music

import "github.com/night5037/e/internal/commands/api"

type TrackPlays struct{}

func (TrackPlays) Spec() api.Spec {
	return api.Spec{
		Number: 139, Category: api.CategoryMusic,
		Name: "trackplays", Aliases: []string{},
		Pattern: "<artist> / <track> [@user]",
		Purpose: "Count plays of one song.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (TrackPlays) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}

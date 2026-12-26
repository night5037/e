package music

import "github.com/night5037/e/internal/commands/api"

type ArtistTags struct{}

func (ArtistTags) Spec() api.Spec {
	return api.Spec{
		Number: 151, Category: api.CategoryMusic,
		Name: "artisttags", Aliases: []string{},
		Pattern: "<artist>",
		Purpose: "Show the leading genre tags for an artist.",
		Mode:    api.Both, Access: api.Anyone,
		GlobalSeconds: 5, UserSeconds: 15,
	}
}

func (ArtistTags) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}

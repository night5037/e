package music

import "github.com/night5037/e/internal/commands/api"

type TopAlbums struct{}

func (TopAlbums) Spec() api.Spec {
	return api.Spec{
		Number: 143, Category: api.CategoryMusic,
		Name: "topalbums", Aliases: []string{"tal"},
		Pattern: "[period] [@user]",
		Purpose: "List up to three most played albums.",
		Mode:    api.Both, Access: api.OptIn,
		GlobalSeconds: 8, UserSeconds: 30,
	}
}

func (TopAlbums) Execute(c api.Context) (string, string) {
	return c.Music(), ""
}

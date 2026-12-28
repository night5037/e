package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/lastfm"
)

func (c *Chat) LoadMusic(path string) error { return c.music.LoadLinks(path) }

const MusicNames = "linklastfm unlinklastfm song scrobbles plays trackplays whoknows topartists toptracks topalbums compat topcompat recenttracks weekplays similarartists artisttags"

func (c *Chat) musicHandler() command.Handler {
	if c.music != nil {
		return c.handleMusic
	}
	c.music = lastfm.New()
	c.music.EnableCatalog()
	c.music.Visible = func(ctx context.Context, actor, other string) bool {
		ok, err := c.people.Allowed(ctx, actor, other, "whoknows", true)
		return err == nil && ok
	}
	return c.handleMusic
}
func (c *Chat) handleMusic(ctx context.Context, r command.Request) (string, error) {
	return c.music.ChatAs(ctx, r.Login, r.UserID, r.SubjectID, r.Command.Name, r.Args), nil
}

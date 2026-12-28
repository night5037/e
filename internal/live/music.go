package live

import (
	"context"
	"github.com/night5037/e/internal/command"
	"github.com/night5037/e/internal/lastfm"
)

const MusicNames = "linklastfm unlinklastfm song scrobbles plays trackplays whoknows topartists toptracks topalbums compat topcompat recenttracks weekplays similarartists artisttags"

func (c *Chat) musicHandler() command.Handler {
	c.music = lastfm.New()
	c.music.EnableCatalog()
	c.music.Visible = func(ctx context.Context, actor, other string) bool {
		ok, err := c.people.Allowed(ctx, actor, other, "whoknows", true)
		return err == nil && ok
	}
	return func(ctx context.Context, r command.Request) (string, error) {
		return c.music.ChatAs(ctx, r.Login, r.UserID, r.SubjectID, r.Command.Name, r.Args), nil
	}
}

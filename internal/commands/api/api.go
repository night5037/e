// Package api defines the shared metadata and execution contract for offline commands.
package api

import (
	"strings"
	"time"
)

const Prefix = "-"

type Category string
type Permission string
type Mode string
type Stage string

const (
	Anyone                Permission = "Anyone"
	Self                  Permission = "Self"
	Owner                 Permission = "Owner"
	OptIn                 Permission = "Opt-in"
	Both                  Mode       = "Both"
	Offline               Mode       = "Offline"
	Live                  Mode       = "Live"
	Preview               Stage      = "Preview"
	Planned               Stage      = "Planned"
	Review                Stage      = "Access review"
	CategoryGeneral       Category   = "General"
	CategoryStatus        Category   = "Status"
	CategoryReminders     Category   = "Reminders"
	CategoryPrivacy       Category   = "Privacy"
	CategoryPreferences   Category   = "Preferences"
	CategoryAliases       Category   = "Aliases"
	CategoryProfiles      Category   = "Profiles"
	CategoryStats         Category   = "Stats"
	CategoryCookies       Category   = "Cookies"
	CategoryAchievements  Category   = "Achievements"
	CategoryPolls         Category   = "Polls"
	CategoryCommunity     Category   = "Community"
	CategoryTwitch        Category   = "Twitch"
	CategoryStreamHistory Category   = "Stream history"
	CategoryEvents        Category   = "Events"
	CategoryEmotes        Category   = "Emotes"
	CategoryMusic         Category   = "Music"
	CategorySports        Category   = "Sports"
	CategoryWeather       Category   = "Weather"
	CategoryTime          Category   = "Time"
	CategoryTV            Category   = "TV"
	CategoryMovies        Category   = "Movies"
	CategoryAnime         Category   = "Anime"
	CategoryGaming        Category   = "Gaming"
	CategoryLanguage      Category   = "Language"
	CategoryBooks         Category   = "Books"
	CategoryUtilities     Category   = "Utilities"
	CategoryYRG           Category   = "YRG"
	CategoryGames         Category   = "Games"
	CategoryAI            Category   = "AI"
	CategoryTools         Category   = "Tools"
)

type Spec struct {
	Number        int        `json:"number"`
	Category      Category   `json:"category"`
	Name          string     `json:"command"`
	Aliases       []string   `json:"aliases"`
	Pattern       string     `json:"arguments"`
	Purpose       string     `json:"purpose"`
	Stage         Stage      `json:"stage"`
	Mode          Mode       `json:"mode"`
	Access        Permission `json:"access"`
	GlobalSeconds int        `json:"global_s"`
	UserSeconds   int        `json:"user_s"`
}

func (s Spec) Syntax() string {
	if s.Pattern == "" {
		return Prefix + s.Name
	}
	return Prefix + s.Name + " " + s.Pattern
}

func (s Spec) Describe() string {
	label := s.Syntax()
	if len(s.Aliases) > 0 {
		label += " (" + Prefix + strings.Join(s.Aliases, ", "+Prefix) + ")"
	}
	return label + " — " + s.Purpose
}

// Command returns one metadata record and runs only after argument validation.
// Registration, not a label in a data file, determines whether it can run.
type Command interface {
	Spec() Spec
	Execute(Context) (reply, diagnostic string)
}

type Away interface {
	Set(user, kind, note string, now time.Time) string
	BRB(user, note string, now time.Time) string
	Back(user string, now time.Time) string
	Status(user, target string, now time.Time, allowed bool) string
	Until(user, clock, note string, now time.Time) string
	Quiet(user, duration string, now time.Time) string
	Resume(user string, now time.Time) string
}

type Context struct {
	ServiceInfo                                 func() string
	Assistant                                   func() string
	Archive                                     func() string
	Ideas                                       func() string
	Awards                                      func() string
	Polls                                       func() string
	Games                                       func() string
	Quiz                                        func() string
	Utility                                     func() string
	Language                                    func() string
	Screen                                      func() string
	Anime                                       func() string
	GameInfo                                    func() string
	Weather                                     func() string
	NBA                                         func() string
	Music                                       func() string
	CatalogEmotes                               func() string
	TwitchEmotes                                func() string
	Franker                                     func() string
	BetterTV                                    func() string
	SevenTV                                     func() string
	Stats                                       func() string
	History                                     func() string
	Emote                                       func() string
	Events                                      func() string
	Aggregate                                   func() string
	Settings, Shortcut, Privacy, Social, Twitch func() (string, string)
	User                                        string
	Args                                        []string
	Now                                         time.Time
	Away                                        Away
	CanView                                     func(target string) bool
	Help                                        func() string
	Timer                                       func(write bool) (string, string)
	Preference                                  func() (string, string)
}

func (c Context) Arg(i int) string {
	if i < 0 || i >= len(c.Args) {
		return ""
	}
	return c.Args[i]
}

package command

import (
	"regexp"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"
)

var dateUS = regexp.MustCompile(`^\d\d-\d\d-\d{4}$`)
var dateISO = regexp.MustCompile(`https?://\S+|\b\d{4}-\d\d-\d\d\b`)

func DisplayDates(line string) string {
	return dateISO.ReplaceAllStringFunc(strings.ReplaceAll(line, "YYYY-MM-DD", "MM-DD-YYYY"), func(v string) string {
		if len(v) != 10 {
			return v
		}
		if t, e := time.Parse(time.DateOnly, v); e == nil {
			return t.Format("01-02-2006")
		}
		return v
	})
}
func LiveSpec(s Spec) Spec {
	s.UserSeconds = 3
	s.GlobalSeconds = 0
	switch s.Name {
	case "loresubmit":
		s.Pattern = "[text]"
		s.Purpose = "Submit public lore for review with ?loresubmit YEAR what happened https://source or use ?loresubmit alone for the submission form."
	case "loresearch":
		s.Purpose = "Search stories by year, name or topic. Repeat to cycle through sources."
	case "gpt":
		s.Purpose = "Ask about YRG, commands or math. Other questions may go to OpenAI. Keep it public and omit personal details."
	case "linecount":
		s.Purpose = "Count messages observed by RageGPT. Use all for up to 366 recorded days."
	case "gn":
		s.Purpose = "Start a sleep timer. Your next message announces how long you slept."
	case "afk":
		s.Purpose = "Start an away timer. Return by chatting, or resume it with ?rafk."
	case "cookie":
		s.Pattern = "[@user]"
		s.UserSeconds = 0
		s.GlobalSeconds = 0
		s.Mode = "Both"
		s.Purpose = "Open a daily fortune or use ?giftcookie @user to give it away."
	case "remind":
		s.Aliases = append(s.Aliases, "reminder")
		s.Purpose = "Use ?reminder alex [duration] note or @alex. For yourself use ?remindme note. No duration means next chat."
	case "quiet":
		s.Aliases = append(s.Aliases, "mute")
	case "offlinerscore":
		s.Aliases = append(s.Aliases, "os")
	case "song":
		s.Purpose = "Show your current or last track and play number. ?song spotify or ?song apple saves your link preference."
	case "whoknows":
		s.Pattern = "[artist]"
		s.Purpose = "Top 15 linked listeners by lifetime plays. ?wk uses your current or last song. Try ?wk Benji Blue Bills or ?wk Benji Blue Bills / Aye Rage."
	case "topartists":
		s.Purpose = "Your 15 most played artists. Defaults to all time."
	case "toptracks":
		s.Aliases = append(s.Aliases, "topsongs")
		s.Purpose = "Your 15 most played songs. Defaults to all time."
	case "linklastfm":
		s.Pattern = "<username>"
		s.Purpose = "Save a public Last.fm profile across restarts. Use ?unlinkfm to remove it."
	}
	return s
}
func LiveParse(in Input) (Request, error) {
	raw := in.Text
	if len(raw) > 2048 || !utf8.ValidString(raw) || strings.IndexFunc(raw, func(r rune) bool { return (r != '\t' && unicode.IsControl(r)) || r == '\u2028' || r == '\u2029' }) >= 0 {
		return Request{}, ErrUnknown
	}
	fields := strings.Fields(raw)
	if len(fields) == 0 || !strings.HasPrefix(raw, "?") {
		return Request{}, ErrUnknown
	}
	trigger := strings.ToLower(fields[0])
	spec, ok := LiveLookup(fields[0][1:])
	if !ok {
		return Request{}, ErrUnknown
	}
	spec = LiveSpec(spec)
	fail := func() (Request, error) { return Request{Command: spec}, ErrUsage }
	args := fields[1:]
	if spec.Name == "song" && len(args) == 1 && (strings.EqualFold(args[0], "spotify") || strings.EqualFold(args[0], "apple")) {
		spec.Pattern = "<text>"
	}
	if len(args) == 0 {
		switch spec.Name {
		case "weekday", "eventday", "until":
			args = []string{time.Now().UTC().Format(time.DateOnly)}
		case "era":
			args = []string{time.Now().UTC().Format("2006")}
		case "dictionary":
			spec.Pattern = "[term]"
		case "time":
			args = []string{"UTC"}
		case "quiet":
			args = []string{"1h"}
		}
	}
	if spec.Name == "linecount" && len(args) == 0 {
		spec.Pattern = "[period]"
		args = []string{"all"}
	}
	if strings.HasPrefix(spec.Pattern, "[channel]") && len(args) > 0 {
		args[0] = strings.TrimPrefix(args[0], "@")
	}
	if spec.Name == "unset" && len(args) > 0 {
		args[0] = strings.TrimPrefix(args[0], "#")
	}
	if strings.Contains(spec.Pattern, "date") || spec.Name == "thisday" {
		for i, v := range args {
			if dateUS.MatchString(v) {
				t, e := time.Parse("01-02-2006", v)
				if e != nil {
					return fail()
				}
				args[i] = t.Format(time.DateOnly)
				if spec.Name == "thisday" {
					args[i] = v[:5]
				}
			}
		}
	}
	if spec.Name == "cookie" && len(args) == 0 && trigger == "?giftcookie" {
		return fail()
	}
	if spec.Name == "cookie" && len(args) > 0 && !strings.HasPrefix(args[0], "@") {
		args[0] = "@" + args[0]
	}
	if spec.Name == "remind" && len(args) > 0 {
		if trigger != "?remindme" && !strings.HasPrefix(args[0], "@") && !argDuration.MatchString(args[0]) && args[0] != "0s" {
			if !argLogin.MatchString(args[0]) {
				return fail()
			}
			args[0] = "@" + args[0]
		}
		if strings.HasPrefix(args[0], "@") {
			if len(args) == 1 || len(args) == 2 && validDelay(args[1]) {
				args = append(args, "Reminder")
			}
			name := "nextchat"
			if validDelay(args[1]) {
				name = "reminduser"
			}
			spec, _ = Lookup(name)
			spec = LiveSpec(spec)
		} else if !validDelay(args[0]) {
			if argDuration.MatchString(args[0]) || args[0] == "0s" {
				return fail()
			}
			spec.Pattern = "<note>"
		}
	}
	if spec.Name == "time" || spec.Name == "timezone" || spec.Name == "steamplayers" || spec.Name == "pokemon" {
		spec.Pattern = "<text>"
	}
	a, ok := parseArgs(spec.Name, spec.Pattern, strings.Join(args, " "))
	if !ok {
		return fail()
	}
	if spec.Name == "remind" && len(a) == 1 {
		a = []string{"0s", a[0]}
	}
	return Request{ID: in.ID, Login: in.Login, DeliveryID: in.DeliveryID, UserID: in.UserID, Command: spec, Args: a}, nil
}
func NewLive(h map[string]Handler) (Router, error) { r, e := New(h); r.live = true; return r, e }

func LiveLookup(name string) (Spec, bool) {
	switch strings.ToLower(name) {
	case "os":
		name = "offlinerscore"
	case "topsongs":
		name = "toptracks"
	case "mute":
		name = "quiet"
	case "reminder":
		name = "remind"
	}
	return Lookup(name)
}

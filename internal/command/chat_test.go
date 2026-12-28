package command

import (
	"strings"
	"testing"
)

func TestChatFirstImpressions(t *testing.T) {
	for input, want := range map[string]string{
		"?weather new york": "weather|new york", "?timezone new york": "timezone|new york", "?nba knicks": "nba|knicks", "?nba New York Knicks 03-10-2026": "nba|New York Knicks|2026-03-10", "?title @KaiCenat": "title|KaiCenat", "?os": "offlinerscore", "?mute 2m": "quiet|2m", "?cookie": "cookie", "?giftcookie alex": "cookie|@alex", "?reminder @alex 2h do homework": "reminduser|@alex|2h|do homework", "?reminder @alex": "nextchat|@alex|Reminder", "?reminder @alex hello there": "nextchat|@alex|hello there", "?remindme do homework": "remind|0s|do homework", "?unset #13": "unset|13", "?anime jjk": "anime|jjk", "?steamplayers Counter Strike": "steamplayers|Counter Strike", "?linkfm example": "linklastfm|example"} {
		r, e := LiveParse(Input{Text: input})
		got := strings.Join(append([]string{r.Command.Name}, r.Args...), "|")
		if e != nil || got != want {
			t.Errorf("%s got %s %v", input, got, e)
		}
	}
	if got := DisplayDates("2026-12-27 https://example.com/2026-12-27"); got != "12-27-2026 https://example.com/2026-12-27" {
		t.Fatal(got)
	}
}

func TestBareReminder(t *testing.T) {
	for _, suffix := range []string{"", " hello there", " 10m check this"} {
		for _, name := range []string{"alex_42", "Jay"} {
			a, e := LiveParse(Input{Text: "?reminder " + name + suffix})
			b, f := LiveParse(Input{Text: "?reminder @" + name + suffix})
			if e != nil || f != nil || a.Command.Name != b.Command.Name || strings.Join(a.Args, " ") != strings.Join(b.Args, " ") || a.Args[0] != "@"+name {
				t.Fatal(a, b, e, f)
			}
		}
	}
	for _, line := range []string{"-ping", "?reminder bad-login hello", "?reminder @@alex msg"} {
		if _, err := LiveParse(Input{Text: line}); err == nil {
			t.Error(line)
		}
	}
}

func TestMusicQueries(t *testing.T) {
	for line, want := range map[string]string{"?song spotify": "song spotify", "?song apple": "song apple", "?wk": "whoknows", "?wk Benji Blue Bills": "whoknows Benji Blue Bills", "?wk Aye Rage by Benji Blue Bills": "whoknows Aye Rage by Benji Blue Bills", "?wk Benji Blue Bills / Aye Rage": "whoknows Benji Blue Bills / Aye Rage", "?topsongs": "toptracks", "?topsongs @alex": "toptracks @alex", "?topartists": "topartists"} {
		r, err := LiveParse(Input{Text: line})
		if err != nil || strings.Join(append([]string{r.Command.Name}, r.Args...), " ") != want {
			t.Error(line, r.Args, err)
		}
	}
}

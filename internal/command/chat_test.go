package command

import (
	"strings"
	"testing"
)

func TestChatFirstImpressions(t *testing.T) {
	for input, want := range map[string]string{
		"-weather new york": "weather|new york", "-timezone new york": "timezone|new york", "-nba knicks": "nba|knicks", "-nba New York Knicks 03-10-2026": "nba|New York Knicks|2026-03-10", "-title @KaiCenat": "title|KaiCenat", "-os": "offlinerscore", "-mute 2m": "quiet|2m", "-cookie": "cookie", "-giftcookie alex": "cookie|@alex", "-reminder @alex 2h do homework": "reminduser|@alex|2h|do homework", "-reminder @alex": "nextchat|@alex|Reminder", "-reminder @alex hello there": "nextchat|@alex|hello there", "-reminder do homework": "remind|0s|do homework", "-unset #13": "unset|13", "-anime jjk": "anime|jjk", "-steamplayers Counter Strike": "steamplayers|Counter Strike", "-linkfm example": "linklastfm|example"} {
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

package command

import (
	"slices"
	"strings"
	"testing"
)

func TestArgsExamples(t *testing.T) {
	for _, tt := range []struct {
		cmd, pattern, input string
		want                []string
	}{
		{"ping", "", "", nil},
		{"afk", "[reason]", "", nil},
		{"afk", "[reason]", "  I'm   Busy  ", []string{"I'm   Busy"}},
		{"remind", "<duration> <note>", "1w1d2h3m4s don't  forget", []string{"1w1d2h3m4s", "don't  forget"}},
		{"gn", "[note]", strings.Repeat("🍎", 400), []string{strings.Repeat("🍎", 400)}},
		{"block", "<@user> <feature>", "@Mixed_123 remind", []string{"@Mixed_123", "remind"}},
		{"eventsearch", "<type> [year]", "raid 2026", []string{"raid", "2026"}},
		{"events", "[channel] [year]", "2026", []string{"2026"}},
		{"linecount", "[@user] [period]", "7d", []string{"7d"}},
		{"topartists", "[period] [@user]", "@Jay", []string{"@Jay"}},
		{"trackplays", "<artist> / <track> [@user]", "AC/DC / Back  In Black @Alex", []string{"AC/DC", "Back  In Black", "@Alex"}},
		{"plays", "<artist> [@user]", "Frank Ocean", []string{"Frank Ocean"}},
		{"episode", "<series> <SxxExx>", "Under the Dome S01E02", []string{"Under the Dome", "S01E02"}},
		{"movie", "<title> [year]", `"Blade Runner 2049" 2017`, []string{"Blade Runner 2049", "2017"}},
		{"movie", "<title> [year]", `"Blade Runner 2049"`, []string{"Blade Runner 2049"}},
		{"nba", "[team] [date]", "2024-02-29", []string{"2024-02-29"}},
		{"poll", "<question> <choice1> <choice2>", `"What's next?" "Plan A" "Plan B"`, []string{"What's next?", "Plan A", "Plan B"}},
		{"alias", "<shortcut> <command> [args]", "np song @MyFriend", []string{"np", "song", "@MyFriend"}},
		{"gpt", "<question>", `$NAME $(pwd) * ; &`, []string{"$NAME $(pwd) * ; &"}},
	} {
		got, ok := parseArgs(tt.cmd, tt.pattern, tt.input)
		if !ok || !slices.Equal(got, tt.want) {
			t.Errorf("%s: got %q, %v", tt.cmd, got, ok)
		}
	}
}

func TestArgsInvalid(t *testing.T) {
	for _, tt := range [][2]string{
		{"<shortcut> <command> [args]", "my-short ping"}, {"<shortcut> <command> [args]", "my_short ping"}, {"<shortcut>", "rem"},
		{"[team] [date]", "MIA 2026-02-30"}, {"[team] [week]", "MIA 0"},
		{"", "extra"}, {"[command]", "foo bar"}, {"<id>", "0"}, {"<id>", "-4"}, {"[page]", "+2"}, {"[page]", "0"}, {"<id>", "18446744073709551616"},
		{"<@user> <feature>", "Alex all"}, {"<@user>", "@foo-bar"}, {"<@user>", "@"}, {"<feature>", "one two"}, {"<feature>", `"one two"`},
		{"<duration> <note>", "0m work"}, {"<duration> <note>", "2m"}, {"<duration>", "3"}, {"<duration>", "1m3"}, {"<duration>", "-1s"}, {"<duration>", "1.2h"}, {"<duration>", "9223372036854775807w"},
		{"<artist> / <track> [@user]", "SZA Saturn"}, {"<artist> / <track> [@user]", "SZA / @CB"}, {"<artist> [@user]", "@CB"},
		{"<series> <SxxExx>", "Under the Dome"}, {"[reason]", `"unfinished`}, {"[note]", strings.Repeat("🍎", 401)}, {"[note]", "a\nb"},
		{"<question> <choice1> <choice2>", "What now? a b"}, {"<question> <choice1> <choice2>", `"Choose" "" b`},
	} {
		if _, ok := parseArgs("", tt[0], tt[1]); ok {
			t.Errorf("accepted %q for %q", tt[1], tt[0])
		}
	}
}

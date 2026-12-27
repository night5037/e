package live

import (
	"github.com/night5037/e/internal/command"
	"strings"
	"testing"
	"time"
)

func TestPlainChatAnswers(t *testing.T) {
	var c Chat
	h := c.quiz.handler()
	run := func(id, line string) string {
		req, err := command.Parse(command.Input{UserID: id, Text: line})
		if err != nil {
			t.Fatal(line, err)
		}
		out, err := h(t.Context(), req)
		if err != nil {
			t.Fatal(line, err)
		}
		return out
	}
	run("42", "?riddle")
	if got := run("43", "?geography"); !strings.Contains(got, "geography") {
		t.Fatal(got)
	}
	if got := run("44", "?yrgtrivia 2018"); !strings.Contains(got, "ImDontai") {
		t.Fatal(got)
	}
	run("45", "?hint")
	if c.MatchQuiz("good morning chat", time.Now()) || !c.MatchQuiz("fortnute", time.Now()) {
		t.Fatal("plain answer match")
	}
	if got := run("46", "?a fortnute"); !strings.Contains(got, "Correct") {
		t.Fatal(got)
	}
	if c.MatchQuiz("Fortnite", time.Now()) {
		t.Fatal("already answered")
	}
	if got := run("42", "?daily"); !strings.Contains(got, "Daily") {
		t.Fatal(got)
	}
	run("42", "?skip")
	run("44", "?skip")
	if got := run("43", "?daily"); !strings.Contains(got, "Bonus round") {
		t.Fatal(got)
	}
}

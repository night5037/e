package main

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

const testURL = "postgresql://bot:private-secret@db.invalid:5432/ragegpt?sslmode=require"

func TestRejectBeforeConnecting(t *testing.T) {
	for _, tc := range []struct {
		name string
		args []string
		url  string
	}{
		{"no args", nil, testURL},
		{"unsupported", []string{"start"}, testURL},
		{"extra", []string{"migrate", testURL}, testURL},
		{"missing", []string{"migrate"}, ""},
		{"blank", []string{"migrate"}, "  "},
		{"dsn", []string{"migrate"}, "password=private-secret"},
		{"other scheme", []string{"migrate"}, "https://db.invalid/ragegpt"},
		{"implicit host", []string{"migrate"}, "postgres:///ragegpt"},
		{"implicit database", []string{"migrate"}, "postgres://db.invalid/"},
		{"parse error", []string{"migrate"}, "postgres://private-secret@db.invalid:bad/ragegpt"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var out, stderr bytes.Buffer
			code := run(context.Background(), tc.args, func(string) string { return tc.url }, &out, &stderr, func(context.Context, string) error {
				t.Fatal("migration called on invalid input")
				return nil
			})
			if code != 2 || out.Len() != 0 || stderr.Len() == 0 || strings.Contains(stderr.String(), "private-secret") {
				t.Fatal("expected redacted usage error")
			}
		})
	}
}

func TestRunMigration(t *testing.T) {
	for _, failure := range []bool{false, true} {
		var out, stderr bytes.Buffer
		calls := 0
		code := run(context.Background(), []string{"migrate"}, func(key string) string {
			if key != "RAGEGPT_DATABASE_URL" {
				t.Fatal("unexpected configuration request")
			}
			return testURL
		}, &out, &stderr, func(ctx context.Context, raw string) error {
			calls++
			deadline, ok := ctx.Deadline()
			if !ok || time.Until(deadline) > migrationTimeout || ctx.Err() != nil || raw != testURL {
				t.Fatal("expected bounded context and configured URL")
			}
			if failure {
				return errors.New("sensitive SQL " + raw)
			}
			return nil
		})
		if calls != 1 || strings.Contains(out.String()+stderr.String(), "private-secret") || strings.Contains(stderr.String(), "sensitive SQL") {
			t.Fatal("incorrect invocation or leaked error")
		}
		if failure {
			if code != 1 || out.Len() != 0 || stderr.Len() == 0 {
				t.Fatal("expected failure on stderr")
			}
		} else if code != 0 || stderr.Len() != 0 || out.Len() == 0 {
			t.Fatal("expected success on stdout")
		}
	}
}

func TestCanceledCommandDoesNotConnect(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	var out, stderr bytes.Buffer
	code := run(ctx, []string{"migrate"}, func(string) string { return testURL }, &out, &stderr, func(context.Context, string) error {
		t.Fatal("migration called despite cancellation")
		return nil
	})
	if code != 1 || !strings.Contains(stderr.String(), "canceled") {
		t.Fatal("expected cancellation")
	}
}

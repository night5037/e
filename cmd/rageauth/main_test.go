package main

import (
	"encoding/base64"
	"os"
	"testing"
)

func TestRequiresConfiguration(t *testing.T) {
	for _, args := range [][]string{nil, {"unknown"}, {"login", "extra"}, {"check"}, {"watch"}, {"revoke"}} {
		t.Setenv("RAGEGPT_VAULT_KEY", "")
		if err := run(t.Context(), args); err == nil {
			t.Fatal("accepted invalid inputs")
		}
	}
	t.Setenv("RAGEGPT_VAULT_KEY", base64.StdEncoding.EncodeToString(make([]byte, 32)))
	t.Setenv("RAGEGPT_CLIENT_ID", "abc")
	t.Setenv("RAGEGPT_BOT_ID", "36926489")
	if err := run(t.Context(), []string{"login"}); err == nil || os.Getenv("RAGEGPT_VAULT_KEY") != "" {
		t.Fatal("accepted channel as bot or inherited key")
	}
}

package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestWindowsKey(t *testing.T) {
	dir := t.TempDir()
	key, err := windowsKey(dir)
	if err != nil || len(key) != 32 {
		t.Fatal("key creation", err)
	}
	next, err := windowsKey(dir)
	if err != nil || !bytes.Equal(key, next) {
		t.Fatal("key recovery", err)
	}
	path := filepath.Join(dir, "windows.key")
	data, err := os.ReadFile(path)
	if err != nil || bytes.Contains(data, key) {
		t.Fatal("unprotected key", err)
	}
	data[len(data)-1] ^= 1
	if err := os.WriteFile(path, data, 0600); err != nil {
		t.Fatal(err)
	}
	if _, err := windowsKey(dir); err == nil {
		t.Fatal("corruption ignored")
	}
}

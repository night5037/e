package config

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	defaults := Config{Port: 37989, Ping: true, Help: true, Paused: false}
	if got, err := Load(path); err != nil || got != defaults || Default() != defaults {
		t.Fatalf("missing: %+v, %v", got, err)
	}
	for raw, want := range map[string]Config{
		"{}":                           defaults,
		`{"help":false,"paused":true}`: {Port: 37989, Ping: true, Paused: true},
		`{"port":0}`:                   {Ping: true, Help: true},
		`{"port":1024}`:                {Port: 1024, Ping: true, Help: true},
		`{"port":65535,"ping":false}`:  {Port: 65535, Help: true},
	} {
		if err := os.WriteFile(path, []byte(raw), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err != nil || got != want {
			t.Errorf("%s: %+v, %v", raw, got, err)
		}
	}
}

func TestRejectInvalid(t *testing.T) {
	path := filepath.Join(t.TempDir(), "settings.json")
	for i, s := range []string{
		"", "null", "[]", "false", "{", "{} []", "{}bad", "{}null",
		`{"ping":true,}`, `{"ping":null}`, `{"paused":1}`, `{"help":"true"}`,
		`{"port":null}`, `{"port":-1}`, `{"port":1023}`, `{"port":65536}`, `{"port":4294967296}`,
		`{"port":1024.0}`, `{"port":"8080"}`, `{"port":{}}`, `{"port":123456789012345678901}`,
		`{"ping":true,"ping":false}`, `{"help":true,"h\u0065lp":true}`, `{"Port":1024}`,
		`{"secret-value":false}`, `{"port":"secret-value"}`, `{"host":"0.0.0.0"}`, "{}" + strings.Repeat(" ", maxBytes),
	} {
		if err := os.WriteFile(path, []byte(s), 0600); err != nil {
			t.Fatal(err)
		}
		if got, err := Load(path); err == nil || strings.Contains(err.Error(), "secret-value") || got != (Config{}) {
			t.Errorf("invalid input %d: %+v, %v", i, got, err)
		}
	}
}

func TestSave(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "private", "settings")
	path := filepath.Join(dir, "settings.json")
	want := Config{Port: 4012, Help: true, Paused: true}
	if err := Save(path, Default()); err != nil {
		t.Fatal(err)
	}
	if err := Save(path, want); err != nil {
		t.Fatal(err)
	}
	for _, p := range []int{-1, 1, 1023, 65536} {
		if err := Save(path, Config{Port: p}); err == nil {
			t.Errorf("accepted port %d", p)
		}
	}
	if got, err := Load(path); err != nil || got != want {
		t.Fatalf("round trip: %+v, %v", got, err)
	}
	if err := Save(dir, Default()); err == nil {
		t.Fatal("replaced a directory")
	}
	if err := Save(filepath.Join(path, "file"), Default()); err == nil {
		t.Fatal("wrote under regular file")
	}
	for _, d := range []string{dir, filepath.Dir(dir)} {
		if entries, err := os.ReadDir(d); err != nil || len(entries) != 1 {
			t.Fatalf("temporary files left: %v %v", entries, err)
		}
	}
	if runtime.GOOS != "windows" {
		for _, p := range []string{path, dir, filepath.Dir(dir)} {
			info, err := os.Stat(p)
			if err != nil {
				t.Fatal(err)
			}
			if info.Mode().Perm()&0077 != 0 {
				t.Errorf("unsafe permissions: %v", info.Mode())
			}
		}
	}
}

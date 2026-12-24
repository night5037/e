package twitchauth

import (
	"bytes"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func fixtureVault(t *testing.T) (Vault, Pair) {
	t.Helper()
	return Vault{filepath.Join(t.TempDir(), "private", "tokens"), bytes.Repeat([]byte{3}, 32), "test-account"}, Pair{"synthetic-access", "synthetic-refresh"}
}

func TestVaultRoundTrip(t *testing.T) {
	v, p := fixtureVault(t)
	if _, err := v.Load(); err != os.ErrNotExist {
		t.Fatalf("missing vault: %v", err)
	}
	var first []byte
	for range 2 {
		if err := v.Save(p); err != nil {
			t.Fatal(err)
		}
		raw, err := os.ReadFile(v.Path)
		if err != nil {
			t.Fatal(err)
		}
		if bytes.Equal(first, raw) || bytes.Contains(raw, []byte(p.Access)) || bytes.Contains(raw, []byte(p.Refresh)) {
			t.Fatal("expected fresh encrypted contents")
		}
		first = raw
		if got, err := v.Load(); err != nil || got != p {
			t.Fatalf("round trip failed: %v", err)
		}
	}
	if runtime.GOOS != "windows" {
		for _, path := range []string{filepath.Dir(v.Path), v.Path} {
			info, err := os.Stat(path)
			if err != nil || info.Mode().Perm()&0077 != 0 {
				t.Fatal("unsafe permissions")
			}
		}
	}
	p.Refresh = "rotated"
	if err := v.Save(p); err != nil {
		t.Fatal(err)
	}
	if got, err := v.Load(); err != nil || got != p {
		t.Fatal("rotation failed")
	}
	for range 2 {
		if err := v.Clear(); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := v.Load(); err != os.ErrNotExist {
		t.Fatal("vault survived clear")
	}
	if entries, err := os.ReadDir(filepath.Dir(v.Path)); err != nil || len(entries) != 0 {
		t.Fatal("leftover files")
	}
}

func TestVaultValidation(t *testing.T) {
	v, p := fixtureVault(t)
	if err := v.Save(p); err != nil {
		t.Fatal(err)
	}
	for _, size := range []int{0, 16, 24, 31, 33} {
		bad := v
		bad.Key = make([]byte, size)
		if bad.Save(p) == nil {
			t.Fatalf("accepted key length %d", size)
		}
	}
	bad := v
	bad.Binding = ""
	if bad.Save(p) == nil {
		t.Fatal("accepted empty binding")
	}
	for _, invalid := range []Pair{{Access: p.Access}, {Refresh: p.Refresh}, {"bad\ninput", p.Refresh}, {strings.Repeat("x", maxVaultBytes), p.Refresh}} {
		if v.Save(invalid) == nil {
			t.Fatal("accepted invalid pair")
		}
	}
	if got, err := v.Load(); err != nil || got != p {
		t.Fatal("failed save damaged existing vault")
	}
}

func TestVaultAuthentication(t *testing.T) {
	v, p := fixtureVault(t)
	if err := v.Save(p); err != nil {
		t.Fatal(err)
	}
	reject := func(other Vault) {
		t.Helper()
		got, err := other.Load()
		if err == nil || err == os.ErrNotExist || got != (Pair{}) || strings.Contains(err.Error(), p.Access) {
			t.Fatal("expected authentication failure without token disclosure")
		}
	}
	other := v
	other.Binding = "different-account"
	reject(other)
	other = v
	other.Key = make([]byte, 32)
	reject(other)
	raw, err := os.ReadFile(v.Path)
	if err != nil {
		t.Fatal(err)
	}
	raw[len(raw)-1] ^= 1
	for _, data := range [][]byte{raw, raw[:5], nil, make([]byte, maxVaultBytes+1)} {
		if err := os.WriteFile(v.Path, data, 0600); err != nil {
			t.Fatal(err)
		}
		reject(v)
	}
}

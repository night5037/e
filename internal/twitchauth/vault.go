package twitchauth

import (
	"crypto/aes"
	"crypto/cipher"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

type Pair struct {
	Access  string `json:"access_token"`
	Refresh string `json:"refresh_token"`
}

// Vault keeps token pairs encrypted under a caller-managed key.
// Binding must be a stable, nonempty identity for this credential set.
type Vault struct {
	Path    string
	Key     []byte
	Binding string
}

const maxVaultBytes = 64 << 10

var (
	errVaultConfig = errors.New("invalid token vault configuration")
	errVaultRead   = errors.New("cannot read or authenticate token vault")
	errVaultWrite  = errors.New("cannot persist token vault")
)

func (v Vault) aead() (cipher.AEAD, error) {
	if len(v.Key) != 32 || strings.TrimSpace(v.Binding) == "" || strings.TrimSpace(v.Path) == "" {
		return nil, errVaultConfig
	}
	block, err := aes.NewCipher(v.Key)
	if err != nil {
		return nil, errVaultConfig
	}
	return cipher.NewGCMWithRandomNonce(block)
}

func validVaultPair(p Pair) bool {
	for _, s := range []string{p.Access, p.Refresh} {
		if s == "" || len(s) > maxVaultBytes || !utf8.ValidString(s) || strings.ContainsAny(s, " \r\n\t\x00") {
			return false
		}
	}
	return true
}

func (v Vault) Load() (Pair, error) {
	a, err := v.aead()
	if err != nil {
		return Pair{}, err
	}
	f, err := os.Open(v.Path)
	if errors.Is(err, os.ErrNotExist) {
		return Pair{}, os.ErrNotExist
	}
	if err != nil {
		return Pair{}, errVaultRead
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, maxVaultBytes+1))
	if err != nil || len(data) > maxVaultBytes {
		return Pair{}, errVaultRead
	}
	raw, err := a.Open(nil, nil, data, []byte(v.Binding))
	if err != nil {
		return Pair{}, errVaultRead
	}
	defer clear(raw)
	var p Pair
	if json.Unmarshal(raw, &p) != nil || !validVaultPair(p) {
		return Pair{}, errVaultRead
	}
	return p, nil
}

func (v Vault) Save(p Pair) error {
	a, err := v.aead()
	if err != nil {
		return err
	}
	if !validVaultPair(p) {
		return errVaultWrite
	}
	raw, err := json.Marshal(p)
	if err != nil {
		return errVaultWrite
	}
	defer clear(raw)
	if len(raw)+a.Overhead() > maxVaultBytes {
		return errVaultWrite
	}
	data := a.Seal(nil, nil, raw, []byte(v.Binding))
	dir := filepath.Dir(v.Path)
	if os.MkdirAll(dir, 0700) != nil {
		return errVaultWrite
	}
	tmp, err := os.CreateTemp(dir, ".vault-*")
	if err != nil {
		return errVaultWrite
	}
	defer os.Remove(tmp.Name())
	if _, err = tmp.Write(data); err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err != nil || closeErr != nil {
		return errVaultWrite
	}
	if os.Rename(tmp.Name(), v.Path) != nil {
		return errVaultWrite
	}
	return nil
}

func (v Vault) Clear() error {
	if strings.TrimSpace(v.Path) == "" {
		return errVaultConfig
	}
	info, err := os.Lstat(v.Path)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil || !info.Mode().IsRegular() {
		return errVaultWrite
	}
	if err = os.Remove(v.Path); err != nil && !errors.Is(err, os.ErrNotExist) {
		return errVaultWrite
	}
	return nil
}

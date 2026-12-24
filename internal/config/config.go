// Package config stores local preview preferences. The listener must bind to loopback.
package config

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
)

type Config struct {
	Port   int  `json:"port"`
	Ping   bool `json:"ping"`
	Help   bool `json:"help"`
	Paused bool `json:"paused"`
}

func Default() Config {
	return Config{Port: 37989, Ping: true, Help: true}
}

const maxBytes = 4096

var errInvalid = errors.New("invalid preview settings: expected a small JSON object with port (0 or 1024 through 65535) and optional boolean ping, help and paused fields")

func validPort(port int64) bool {
	return port == 0 || (port >= 1024 && port <= 65535)
}

func Load(path string) (Config, error) {
	file, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return Default(), nil
	}
	if err != nil {
		return Config{}, errors.New("cannot open preview settings")
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxBytes+1))
	if err != nil {
		return Config{}, errors.New("cannot read preview settings")
	}
	if len(data) > maxBytes {
		return Config{}, errInvalid
	}

	// Inspect tokens to reject duplicate keys, nulls and case variants.
	// Never return parser errors that could include private input.
	d := json.NewDecoder(bytes.NewReader(data))
	d.UseNumber()
	if tok, err := d.Token(); err != nil || tok != json.Delim('{') {
		return Config{}, errInvalid
	}
	c := Default()
	seen := make(map[string]bool)
	for d.More() {
		key, err := d.Token()
		name, ok := key.(string)
		if err != nil || !ok || seen[name] {
			return Config{}, errInvalid
		}
		seen[name] = true
		v, err := d.Token()
		if err != nil {
			return Config{}, errInvalid
		}
		switch name {
		case "port":
			n, ok := v.(json.Number)
			if !ok {
				return Config{}, errInvalid
			}
			p, err := n.Int64()
			if err != nil || !validPort(p) {
				return Config{}, errInvalid
			}
			c.Port = int(p)
		case "ping":
			c.Ping, ok = v.(bool)
		case "help":
			c.Help, ok = v.(bool)
		case "paused":
			c.Paused, ok = v.(bool)
		default:
			return Config{}, errInvalid
		}
		if !ok {
			return Config{}, errInvalid
		}
	}
	if tok, err := d.Token(); err != nil || tok != json.Delim('}') {
		return Config{}, errInvalid
	}
	if _, err := d.Token(); err != io.EOF {
		return Config{}, errInvalid
	}
	return c, nil
}

func Save(path string, c Config) error {
	if !validPort(int64(c.Port)) {
		return errInvalid
	}
	return WriteLocal(path, c)
}

// WriteLocal atomically replaces a local JSON file after syncing its contents.
func WriteLocal(path string, c any) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return errors.New("cannot create preview settings directory")
	}
	tmp, err := os.CreateTemp(dir, ".settings-*")
	if err != nil {
		return errors.New("cannot create temporary settings file")
	}
	defer os.Remove(tmp.Name())
	enc := json.NewEncoder(tmp)
	enc.SetIndent("", "  ")
	err = enc.Encode(c)
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err != nil || closeErr != nil {
		return errors.New("cannot write preview settings")
	}
	if err := os.Rename(tmp.Name(), path); err != nil {
		return errors.New("cannot replace preview settings")
	}
	return nil
}

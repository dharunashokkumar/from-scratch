// Package config stores the fromscratch CLI settings:
// $XDG_CONFIG_HOME/fromscratch/config.json (default ~/.config/fromscratch).
// The file holds an API token, so it is written with mode 0600 in a 0700 dir.
package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
)

// DefaultServer is used when neither a flag, the environment nor the config
// file names a server.
const DefaultServer = "http://localhost:8080"

// Environment variables read by the CLI.
const (
	EnvServer = "FROMSCRATCH_SERVER"
	EnvToken  = "FROMSCRATCH_TOKEN"
)

// Config is the on-disk config file.
type Config struct {
	Server string `json:"server,omitempty"`
	Token  string `json:"token,omitempty"`
	Email  string `json:"email,omitempty"`
}

// Dir returns the config directory.
func Dir() (string, error) {
	if x := os.Getenv("XDG_CONFIG_HOME"); x != "" {
		return filepath.Join(x, "fromscratch"), nil
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return "", fmt.Errorf("find home dir: %w", err)
	}
	return filepath.Join(home, ".config", "fromscratch"), nil
}

// Path returns the config file path.
func Path() (string, error) {
	d, err := Dir()
	if err != nil {
		return "", err
	}
	return filepath.Join(d, "config.json"), nil
}

// Load reads the config file. A missing file is an empty config.
func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if errors.Is(err, fs.ErrNotExist) {
		return &Config{}, nil
	}
	if err != nil {
		return nil, err
	}
	var c Config
	if err := json.Unmarshal(b, &c); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return &c, nil
}

// Save writes the config atomically with mode 0600 (dir 0700).
func Save(path string, c *Config) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0o700); err != nil {
		return err
	}
	_ = os.Chmod(dir, 0o700)
	b, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return err
	}
	tmp, err := os.CreateTemp(dir, ".config-*.json")
	if err != nil {
		return err
	}
	defer os.Remove(tmp.Name())
	if err := tmp.Chmod(0o600); err != nil {
		tmp.Close()
		return err
	}
	if _, err := tmp.Write(append(b, '\n')); err != nil {
		tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	return os.Rename(tmp.Name(), path)
}

// NormalizeServer trims spaces and trailing slashes and checks the scheme.
func NormalizeServer(s string) (string, error) {
	s = strings.TrimRight(strings.TrimSpace(s), "/")
	if !strings.HasPrefix(s, "http://") && !strings.HasPrefix(s, "https://") {
		return "", fmt.Errorf("server URL must start with http:// or https:// (got %q)", s)
	}
	return s, nil
}

// Resolved is the effective server and token for one command.
type Resolved struct {
	Server string
	Token  string
	Email  string
	// TokenSource says where the token came from: "env", "config" or "".
	TokenSource string
}

// Resolve picks the server (flag > FROMSCRATCH_SERVER > config > default) and
// the token (FROMSCRATCH_TOKEN > config). A token from the config file is only
// used when it was issued by the same server, so a --server pointing elsewhere
// never receives it.
func Resolve(c *Config, serverFlag string, getenv func(string) string) (*Resolved, error) {
	if getenv == nil {
		getenv = os.Getenv
	}
	server := serverFlag
	if server == "" {
		server = getenv(EnvServer)
	}
	if server == "" {
		server = c.Server
	}
	if server == "" {
		server = DefaultServer
	}
	server, err := NormalizeServer(server)
	if err != nil {
		return nil, err
	}
	r := &Resolved{Server: server}
	if t := getenv(EnvToken); t != "" {
		r.Token, r.TokenSource = t, "env"
		return r, nil
	}
	cs, _ := NormalizeServer(c.Server)
	if c.Token != "" && (c.Server == "" || cs == server) {
		r.Token, r.Email, r.TokenSource = c.Token, c.Email, "config"
	}
	return r, nil
}

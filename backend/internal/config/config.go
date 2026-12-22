// Package config reads the server configuration from FS_* environment variables.
package config

import (
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Registration modes (FS_REGISTRATION).
const (
	RegistrationOpen      = "open"       // anyone can register
	RegistrationFirstOnly = "first-only" // only the first user (the owner) can self-register
	RegistrationClosed    = "closed"     // v0: same as first-only (owner bootstrap only)
)

// Config is the whole server configuration.
type Config struct {
	Addr         string // FS_ADDR, default :8080
	DatabaseURL  string // FS_DATABASE_URL, required for serve/migrate/create-token
	ContentDir   string // FS_CONTENT_DIR, default ./content
	BaseURL      string // FS_BASE_URL, default http://localhost:8080 (no trailing slash)
	D2Path       string // FS_D2_PATH, "" = look up d2 on PATH
	DownloadDir  string // FS_DOWNLOAD_DIR: built command line tools offered at /download/
	CacheDir     string // FS_CACHE_DIR: rendered diagrams, "" = memory only
	CookieSecure bool   // FS_COOKIE_SECURE, default true unless BaseURL is http://
	Dev          bool   // FS_DEV: reload templates and content
	UIDir        string // FS_UI_DIR, default ./ui
	Registration string // FS_REGISTRATION: open | first-only (default) | closed
	OwnerSignup  bool   // FS_ALLOW_OWNER_SIGNUP: with open, the first web sign-up becomes the owner
	LogLevel     slog.Level
	Secret       []byte // FS_SECRET (hex, >= 32 bytes); nil = generate at startup
	TrustProxy   bool   // FS_TRUST_PROXY: take the client IP from CF-Connecting-IP / X-Forwarded-For
}

// Load reads the environment. It does not require FS_DATABASE_URL; commands
// that need the database call RequireDatabase.
func Load() (Config, error) { return load(os.Getenv) }

func load(getenv func(string) string) (Config, error) {
	c := Config{
		Addr:         def(getenv("FS_ADDR"), ":8080"),
		DatabaseURL:  strings.TrimSpace(getenv("FS_DATABASE_URL")),
		ContentDir:   def(getenv("FS_CONTENT_DIR"), "./content"),
		BaseURL:      strings.TrimRight(def(getenv("FS_BASE_URL"), "http://localhost:8080"), "/"),
		D2Path:       strings.TrimSpace(getenv("FS_D2_PATH")),
		DownloadDir:  strings.TrimSpace(getenv("FS_DOWNLOAD_DIR")),
		CacheDir:     strings.TrimSpace(getenv("FS_CACHE_DIR")),
		UIDir:        def(getenv("FS_UI_DIR"), "./ui"),
		Registration: strings.ToLower(def(getenv("FS_REGISTRATION"), RegistrationFirstOnly)),
	}
	var errs []error

	u, err := url.Parse(c.BaseURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		errs = append(errs, fmt.Errorf("FS_BASE_URL %q: must be an absolute http(s) URL", c.BaseURL))
	}

	c.CookieSecure = !strings.HasPrefix(c.BaseURL, "http://")
	if v := getenv("FS_COOKIE_SECURE"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("FS_COOKIE_SECURE %q: %w", v, err))
		}
		c.CookieSecure = b
	}
	if v := getenv("FS_DEV"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("FS_DEV %q: %w", v, err))
		}
		c.Dev = b
	}
	if v := getenv("FS_TRUST_PROXY"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("FS_TRUST_PROXY %q: %w", v, err))
		}
		c.TrustProxy = b
	}

	if v := getenv("FS_ALLOW_OWNER_SIGNUP"); v != "" {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("FS_ALLOW_OWNER_SIGNUP %q: %w", v, err))
		}
		c.OwnerSignup = b
	}

	switch c.Registration {
	case RegistrationOpen, RegistrationFirstOnly, RegistrationClosed:
	default:
		errs = append(errs, fmt.Errorf("FS_REGISTRATION %q: want open, first-only or closed", c.Registration))
	}

	switch lv := strings.ToLower(def(getenv("FS_LOG_LEVEL"), "info")); lv {
	case "debug":
		c.LogLevel = slog.LevelDebug
	case "info":
		c.LogLevel = slog.LevelInfo
	case "warn", "warning":
		c.LogLevel = slog.LevelWarn
	case "error":
		c.LogLevel = slog.LevelError
	default:
		errs = append(errs, fmt.Errorf("FS_LOG_LEVEL %q: want debug, info, warn or error", lv))
	}

	if v := strings.TrimSpace(getenv("FS_SECRET")); v != "" {
		b, err := hex.DecodeString(v)
		switch {
		case err != nil:
			errs = append(errs, fmt.Errorf("FS_SECRET: not hex: %w", err))
		case len(b) < 32:
			errs = append(errs, errors.New("FS_SECRET: need at least 32 bytes (64 hex chars)"))
		default:
			c.Secret = b
		}
	}
	return c, errors.Join(errs...)
}

// RequireDatabase returns an error when FS_DATABASE_URL is empty.
func (c Config) RequireDatabase() error {
	if c.DatabaseURL == "" {
		return errors.New("FS_DATABASE_URL is required")
	}
	return nil
}

func def(v, d string) string {
	v = strings.TrimSpace(v)
	if v == "" {
		return d
	}
	return v
}

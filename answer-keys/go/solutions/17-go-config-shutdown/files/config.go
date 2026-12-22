// Package notesapi is the skeleton of Anu's notes API: configuration,
// the HTTP server and its lifecycle.
package notesapi

import (
	"errors"
	"fmt"
	"strconv"
	"time"
)

// Config is everything the service needs to start.
type Config struct {
	Addr              string
	ReadTimeout       time.Duration
	ReadHeaderTimeout time.Duration
	WriteTimeout      time.Duration
	IdleTimeout       time.Duration
	ShutdownTimeout   time.Duration
	MaxNotes          int
	Debug             bool
}

// LoadConfig builds a Config from lookup (os.LookupEnv in production).
func LoadConfig(lookup func(string) (string, bool)) (Config, error) {
	cfg := Config{
		Addr:              "127.0.0.1:8080",
		ReadTimeout:       5 * time.Second,
		ReadHeaderTimeout: 2 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
		ShutdownTimeout:   10 * time.Second,
		MaxNotes:          1000,
	}
	var errs []error

	if v, ok := lookup("NOTES_ADDR"); ok {
		if v == "" {
			errs = append(errs, errors.New("NOTES_ADDR is set but empty"))
		} else {
			cfg.Addr = v
		}
	}

	duration := func(name string, dst *time.Duration) {
		v, ok := lookup(name)
		if !ok {
			return
		}
		d, err := time.ParseDuration(v)
		if err != nil || d <= 0 {
			errs = append(errs, fmt.Errorf("%s: %q is not a positive duration like 5s or 250ms", name, v))
			return
		}
		*dst = d
	}
	duration("NOTES_READ_TIMEOUT", &cfg.ReadTimeout)
	duration("NOTES_READ_HEADER_TIMEOUT", &cfg.ReadHeaderTimeout)
	duration("NOTES_WRITE_TIMEOUT", &cfg.WriteTimeout)
	duration("NOTES_IDLE_TIMEOUT", &cfg.IdleTimeout)
	duration("NOTES_SHUTDOWN_TIMEOUT", &cfg.ShutdownTimeout)

	if v, ok := lookup("NOTES_MAX_NOTES"); ok {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			errs = append(errs, fmt.Errorf("NOTES_MAX_NOTES: %q is not a whole number above 0", v))
		} else {
			cfg.MaxNotes = n
		}
	}
	if v, ok := lookup("NOTES_DEBUG"); ok {
		b, err := strconv.ParseBool(v)
		if err != nil {
			errs = append(errs, fmt.Errorf("NOTES_DEBUG: %q is not true or false", v))
		} else {
			cfg.Debug = b
		}
	}

	if err := errors.Join(errs...); err != nil {
		return Config{}, err
	}
	return cfg, nil
}

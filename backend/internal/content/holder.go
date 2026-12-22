package content

import (
	"context"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"io/fs"
	"log/slog"
	"path/filepath"
	"sync"
	"sync/atomic"
	"time"
)

// Holder keeps the current Library and swaps it atomically on reload.
// Get is lock-free and goroutine-safe; Reload calls are serialised.
type Holder struct {
	root string
	opts Options
	lib  atomic.Pointer[Library]
	mu   sync.Mutex // serialises Reload
	fp   [32]byte   // fingerprint of the last loaded tree (guarded by mu)
}

// NewHolder loads root once. error only for I/O problems on root.
func NewHolder(root string, opts Options) (*Holder, []Problem, error) {
	h := &Holder{root: root, opts: opts}
	ps, err := h.Reload()
	if err != nil {
		return nil, ps, err
	}
	return h, ps, nil
}

// Get returns the current library (never nil after a successful NewHolder).
func (h *Holder) Get() *Library { return h.lib.Load() }

// Root returns the content root the holder loads from.
func (h *Holder) Root() string { return h.root }

// Reload loads the tree again and swaps it in. On an I/O error the old
// library is kept.
func (h *Holder) Reload() ([]Problem, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	fp, _ := fingerprint(h.root)
	lib, ps, err := Load(h.root, h.opts)
	if err != nil {
		return ps, err
	}
	h.lib.Store(lib)
	h.fp = fp
	return ps, nil
}

// Watch polls file sizes and mtimes under root every interval (default 2s)
// and reloads when anything changed, until ctx is done. log may be nil.
func (h *Holder) Watch(ctx context.Context, every time.Duration, log *slog.Logger) {
	if every <= 0 {
		every = 2 * time.Second
	}
	if log == nil {
		log = slog.Default()
	}
	tk := time.NewTicker(every)
	defer tk.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-tk.C:
		}
		fp, err := fingerprint(h.root)
		if err != nil {
			log.Warn("content watch: scan failed", "root", h.root, "err", err)
			continue
		}
		h.mu.Lock()
		same := fp == h.fp
		h.mu.Unlock()
		if same {
			continue
		}
		ps, err := h.Reload()
		if err != nil {
			log.Error("content reload failed; keeping previous library", "err", err)
			continue
		}
		e, w := CountProblems(ps)
		lib := h.Get()
		log.Info("content reloaded", "tracks", len(lib.Tracks), "lessons", len(lib.Lessons), "errors", e, "warnings", w)
		for _, p := range ps {
			if p.Severity == SevError {
				log.Warn("content problem", "path", p.Path, "msg", p.Msg)
			}
		}
	}
}

// fingerprint hashes path, size and mtime of every file under root/tracks,
// and paths.yaml.
func fingerprint(root string) ([32]byte, error) {
	hs := sha256.New()
	var b [16]byte
	add := func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			if errors.Is(err, fs.ErrNotExist) {
				return nil
			}
			return err
		}
		info, err := d.Info()
		if err != nil {
			return nil
		}
		hs.Write([]byte(p))
		binary.LittleEndian.PutUint64(b[:8], uint64(info.Size()))
		binary.LittleEndian.PutUint64(b[8:], uint64(info.ModTime().UnixNano()))
		hs.Write(b[:])
		return nil
	}
	err := errors.Join(filepath.WalkDir(filepath.Join(root, "tracks"), add), filepath.WalkDir(filepath.Join(root, "paths.yaml"), add))
	var out [32]byte
	copy(out[:], hs.Sum(nil))
	return out, err
}

package auth

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync/atomic"
	"time"

	"golang.org/x/crypto/argon2"
)

// argon2Params are the argon2id cost parameters. They are written into every
// PHC string, so changing them later only affects new hashes.
type argon2Params struct {
	Memory  uint32 // KiB
	Time    uint32
	Threads uint8
	SaltLen int
	KeyLen  int
}

// defaultParams: m=64 MiB, t=3, p=2, 16-byte salt, 32-byte key. Tests lower it.
var defaultParams = argon2Params{Memory: 64 * 1024, Time: 3, Threads: 2, SaltLen: 16, KeyLen: 32}

// MinPasswordLen is the minimum password length in characters.
const MinPasswordLen = 10

// MaxPasswordLen is the maximum password length in bytes.
const MaxPasswordLen = 1024

// One argon2 run needs 64 MiB, so sign-ins and sign-ups share a small number
// of slots: 2 runs = 128 MiB, which fits a 1 GB container. A bounded number of
// requests may wait for a slot, for a bounded time; the rest get ErrBusy
// instead of piling up in memory.
const (
	hashSlots   = 2
	maxHashWait = 32
	hashTimeout = 10 * time.Second
)

var (
	hashSem     = make(chan struct{}, hashSlots)
	hashWaiting atomic.Int32
)

// acquireHash takes an argon2 slot. The caller must call releaseHash.
func acquireHash(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err // the visitor is gone; do not spend 64 MiB on them
	}
	select {
	case hashSem <- struct{}{}:
		return nil
	default:
	}
	defer hashWaiting.Add(-1)
	if hashWaiting.Add(1) > maxHashWait {
		return ErrBusy
	}
	t := time.NewTimer(hashTimeout)
	defer t.Stop()
	select {
	case hashSem <- struct{}{}:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return ErrBusy
	}
}

func releaseHash() { <-hashSem }

var b64 = base64.RawStdEncoding

// HashPassword returns an argon2id PHC string:
// $argon2id$v=19$m=65536,t=3,p=2$<salt>$<hash> (raw std base64, no padding).
func HashPassword(password string) (string, error) {
	return hashCtx(context.Background(), password, defaultParams)
}

func hashWith(password string, p argon2Params) (string, error) {
	return hashCtx(context.Background(), password, p)
}

func hashCtx(ctx context.Context, password string, p argon2Params) (string, error) {
	salt := make([]byte, p.SaltLen)
	if _, err := rand.Read(salt); err != nil {
		return "", err
	}
	if err := acquireHash(ctx); err != nil {
		return "", err
	}
	defer releaseHash()
	key := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, uint32(p.KeyLen))
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s",
		argon2.Version, p.Memory, p.Time, p.Threads, b64.EncodeToString(salt), b64.EncodeToString(key)), nil
}

var errBadPHC = errors.New("auth: malformed password hash")

// parsePHC parses an argon2id PHC string.
func parsePHC(s string) (p argon2Params, salt, key []byte, err error) {
	parts := strings.Split(s, "$")
	// "", "argon2id", "v=19", "m=..,t=..,p=..", salt, hash
	if len(parts) != 6 || parts[0] != "" || parts[1] != "argon2id" {
		return p, nil, nil, errBadPHC
	}
	if parts[2] != "v="+strconv.Itoa(argon2.Version) {
		return p, nil, nil, fmt.Errorf("auth: unsupported argon2 version %q", parts[2])
	}
	var seen int
	for _, kv := range strings.Split(parts[3], ",") {
		k, v, ok := strings.Cut(kv, "=")
		if !ok {
			return p, nil, nil, errBadPHC
		}
		n, perr := strconv.ParseUint(v, 10, 32)
		if perr != nil || n == 0 {
			return p, nil, nil, errBadPHC
		}
		switch k {
		case "m":
			p.Memory = uint32(n)
			seen |= 1
		case "t":
			p.Time = uint32(n)
			seen |= 2
		case "p":
			if n > 255 {
				return p, nil, nil, errBadPHC
			}
			p.Threads = uint8(n)
			seen |= 4
		default:
			return p, nil, nil, errBadPHC
		}
	}
	if seen != 7 {
		return p, nil, nil, errBadPHC
	}
	if salt, err = b64.DecodeString(parts[4]); err != nil || len(salt) == 0 {
		return p, nil, nil, errBadPHC
	}
	if key, err = b64.DecodeString(parts[5]); err != nil || len(key) == 0 {
		return p, nil, nil, errBadPHC
	}
	// Refuse absurd costs from a tampered row (DoS guard): <= 1 GiB, t <= 64.
	if p.Memory > 1<<20 || p.Time > 64 {
		return p, nil, nil, errBadPHC
	}
	p.SaltLen, p.KeyLen = len(salt), len(key)
	return p, salt, key, nil
}

// VerifyPassword reports whether password matches the PHC hash (constant-time).
func VerifyPassword(phc, password string) (bool, error) {
	return verifyCtx(context.Background(), phc, password)
}

func verifyCtx(ctx context.Context, phc, password string) (bool, error) {
	p, salt, key, err := parsePHC(phc)
	if err != nil {
		return false, err
	}
	if err := acquireHash(ctx); err != nil {
		return false, err
	}
	defer releaseHash()
	got := argon2.IDKey([]byte(password), salt, p.Time, p.Memory, p.Threads, uint32(len(key)))
	return subtle.ConstantTimeCompare(got, key) == 1, nil
}

// dummyPHC is verified against when the user does not exist, so that login
// timing does not reveal which emails are registered.
func dummyPHC() string {
	p := defaultParams
	return fmt.Sprintf("$argon2id$v=%d$m=%d,t=%d,p=%d$%s$%s", argon2.Version,
		p.Memory, p.Time, p.Threads, b64.EncodeToString(make([]byte, 16)), b64.EncodeToString(make([]byte, p.KeyLen)))
}

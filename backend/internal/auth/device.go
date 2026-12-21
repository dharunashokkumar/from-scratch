package auth

import (
	"context"
	"crypto/rand"
	"errors"
	"math/big"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// userCodeAlphabet has no vowels (no accidental words) and no look-alikes.
const userCodeAlphabet = "BCDFGHJKLMNPQRSTVWXZ"

// Device-flow poll error codes (RFC 8628 names; see protocol package).
const (
	DeviceErrPending      = "authorization_pending"
	DeviceErrSlowDown     = "slow_down"
	DeviceErrAccessDenied = "access_denied"
	DeviceErrExpired      = "expired_token"
	DeviceErrInvalidGrant = "invalid_grant"
)

func newUserCode() string {
	var b strings.Builder
	n := big.NewInt(int64(len(userCodeAlphabet)))
	for i := 0; i < 8; i++ {
		if i == 4 {
			b.WriteByte('-')
		}
		x, err := rand.Int(rand.Reader, n)
		if err != nil {
			panic(err)
		}
		b.WriteByte(userCodeAlphabet[x.Int64()])
	}
	return b.String()
}

// NormalizeUserCode upper-cases, drops spaces/dashes and re-inserts the dash:
// "wdjb mjht" -> "WDJB-MJHT". Returns "" if it cannot be a valid code.
func NormalizeUserCode(c string) string {
	var b strings.Builder
	for _, r := range strings.ToUpper(c) {
		switch {
		case r == '-' || r == ' ' || r == '\t':
		case strings.ContainsRune(userCodeAlphabet, r):
			b.WriteRune(r)
		default:
			return ""
		}
	}
	s := b.String()
	if len(s) != 8 {
		return ""
	}
	return s[:4] + "-" + s[4:]
}

// DeviceTiming returns the device-code lifetime and poll interval.
func (s *Service) DeviceTiming() (ttl, interval time.Duration) {
	return s.opt.DeviceTTL, s.opt.DeviceInterval
}

// StartDevice creates a pending device code. It returns the raw device code
// (secret, for the CLI) and the stored record (with the user code).
func (s *Service) StartDevice(ctx context.Context, clientName string) (string, *store.DeviceCode, error) {
	clientName = strings.TrimSpace(clientName)
	if clientName == "" {
		clientName = "fromscratch"
	}
	if len(clientName) > 80 {
		clientName = clientName[:80]
	}
	now := s.now()
	var lastErr error
	for i := 0; i < 5; i++ {
		raw := randToken()
		d := &store.DeviceCode{
			DeviceCodeHash: HashToken(raw), UserCode: newUserCode(), Status: store.DevicePending,
			ClientName: clientName, ExpiresAt: now.Add(s.opt.DeviceTTL), CreatedAt: now,
		}
		err := s.st.CreateDeviceCode(ctx, d)
		if err == nil {
			return raw, d, nil
		}
		if !errors.Is(err, store.ErrConflict) {
			return "", nil, err
		}
		lastErr = err // user code collision: try another
	}
	return "", nil, lastErr
}

// LookupDevice finds a non-expired device code by user code (any formatting).
func (s *Service) LookupDevice(ctx context.Context, userCode string) (*store.DeviceCode, error) {
	c := NormalizeUserCode(userCode)
	if c == "" {
		return nil, store.ErrNotFound
	}
	d, err := s.st.DeviceByUserCode(ctx, c)
	if err != nil {
		return nil, err
	}
	if !s.now().Before(d.ExpiresAt) {
		return nil, store.ErrNotFound
	}
	return d, nil
}

func (s *Service) pendingDevice(ctx context.Context, userCode string) (*store.DeviceCode, error) {
	d, err := s.LookupDevice(ctx, userCode)
	if errors.Is(err, store.ErrNotFound) {
		return nil, ErrDeviceInvalid
	}
	if err != nil {
		return nil, err
	}
	if d.Status != store.DevicePending {
		return nil, ErrDeviceUsed
	}
	return d, nil
}

// ApproveDevice binds a pending code to u.
func (s *Service) ApproveDevice(ctx context.Context, userCode string, u *store.User) error {
	if u == nil {
		return errStr("no user")
	}
	s.devMu.Lock()
	defer s.devMu.Unlock()
	d, err := s.pendingDevice(ctx, userCode)
	if err != nil {
		return err
	}
	id := u.ID
	return s.st.SetDeviceStatus(ctx, d.DeviceCodeHash, store.DeviceApproved, &id)
}

// DenyDevice rejects a pending code.
func (s *Service) DenyDevice(ctx context.Context, userCode string) error {
	s.devMu.Lock()
	defer s.devMu.Unlock()
	d, err := s.pendingDevice(ctx, userCode)
	if err != nil {
		return err
	}
	return s.st.SetDeviceStatus(ctx, d.DeviceCodeHash, store.DeviceDenied, nil)
}

// PollDevice is the CLI's token poll. On success it returns a new raw API
// token (named "cli: <client_name>") exactly once; otherwise errCode is an RFC
// 8628 error: authorization_pending, slow_down, access_denied, expired_token,
// or invalid_grant (unknown code). err is set only for internal failures.
func (s *Service) PollDevice(ctx context.Context, deviceCode string) (raw string, u *store.User, errCode string) {
	raw, u, errCode, _ = s.pollDevice(ctx, deviceCode)
	return raw, u, errCode
}

// PollDeviceErr is PollDevice with the internal error exposed (errCode "server_error").
func (s *Service) PollDeviceErr(ctx context.Context, deviceCode string) (string, *store.User, string, error) {
	return s.pollDevice(ctx, deviceCode)
}

func (s *Service) pollDevice(ctx context.Context, deviceCode string) (string, *store.User, string, error) {
	deviceCode = strings.TrimSpace(deviceCode)
	if deviceCode == "" {
		return "", nil, DeviceErrInvalidGrant, nil
	}
	h := HashToken(deviceCode)

	s.devMu.Lock()
	defer s.devMu.Unlock()
	now := s.now()

	d, err := s.st.DeviceByHash(ctx, h)
	if errors.Is(err, store.ErrNotFound) {
		return "", nil, DeviceErrInvalidGrant, nil
	}
	if err != nil {
		return "", nil, "server_error", err
	}
	if !now.Before(d.ExpiresAt) {
		delete(s.lastPoll, h)
		return "", nil, DeviceErrExpired, nil
	}

	// Prune old poll records, then apply the interval.
	for k, t := range s.lastPoll {
		if now.Sub(t) > s.opt.DeviceTTL+time.Minute {
			delete(s.lastPoll, k)
		}
	}
	last, seen := s.lastPoll[h]
	s.lastPoll[h] = now
	if seen && now.Sub(last) < s.opt.DeviceInterval {
		return "", nil, DeviceErrSlowDown, nil
	}

	switch d.Status {
	case store.DevicePending:
		return "", nil, DeviceErrPending, nil
	case store.DeviceDenied:
		return "", nil, DeviceErrAccessDenied, nil
	case store.DeviceConsumed:
		return "", nil, DeviceErrExpired, nil
	case store.DeviceApproved:
	default:
		return "", nil, DeviceErrInvalidGrant, nil
	}
	if d.UserID == nil {
		return "", nil, "server_error", errors.New("auth: approved device code without user")
	}
	u, err := s.st.UserByID(ctx, *d.UserID)
	if err != nil {
		return "", nil, "server_error", err
	}
	// Mark consumed first: a token must never be handed out twice.
	if err := s.st.SetDeviceStatus(ctx, h, store.DeviceConsumed, d.UserID); err != nil {
		return "", nil, "server_error", err
	}
	raw, _, err := s.CreateAPIToken(ctx, u, "cli: "+d.ClientName)
	if err != nil {
		return "", nil, "server_error", err
	}
	delete(s.lastPoll, h)
	return raw, u, "", nil
}

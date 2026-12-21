package client

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// Device-flow end states (RFC 8628 section 3.5).
var (
	ErrAccessDenied = errors.New("login was denied in the browser")
	ErrExpired      = errors.New("the login code expired before it was approved; run `fromscratch login` again")
)

// DeviceLogin runs the OAuth 2.0 device authorization grant (RFC 8628)
// against the from-scratch server.
type DeviceLogin struct {
	Client     *Client
	ClientName string
	// Show is called once with the code to display to the user.
	Show func(*protocol.DeviceCodeResponse)
	// Sleep waits between polls; tests replace it. Default: a timer that
	// stops when ctx is done.
	Sleep func(ctx context.Context, d time.Duration) error
	// Now is the clock used for the expiry deadline.
	Now func() time.Time
}

func sleepCtx(ctx context.Context, d time.Duration) error {
	t := time.NewTimer(d)
	defer t.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-t.C:
		return nil
	}
}

// Run starts the flow and polls until the user approves, denies or the code
// expires.
func (d *DeviceLogin) Run(ctx context.Context) (*protocol.TokenResponse, error) {
	sleep, now := d.Sleep, d.Now
	if sleep == nil {
		sleep = sleepCtx
	}
	if now == nil {
		now = time.Now
	}
	var dc protocol.DeviceCodeResponse
	if err := d.Client.Do(ctx, http.MethodPost, protocol.PathDeviceCode, protocol.DeviceCodeRequest{ClientName: d.ClientName}, &dc); err != nil {
		return nil, fmt.Errorf("start login: %w", err)
	}
	if dc.DeviceCode == "" || dc.UserCode == "" {
		return nil, errors.New("start login: server sent no device code")
	}
	if d.Show != nil {
		d.Show(&dc)
	}
	interval := time.Duration(dc.Interval) * time.Second
	if interval <= 0 {
		interval = 5 * time.Second // RFC 8628 default
	}
	expires := time.Duration(dc.ExpiresIn) * time.Second
	if expires <= 0 {
		expires = 15 * time.Minute
	}
	deadline := now().Add(expires)
	netFailures := 0
	for {
		if err := sleep(ctx, interval); err != nil {
			return nil, err
		}
		if now().After(deadline) {
			return nil, ErrExpired
		}
		var tr protocol.TokenResponse
		err := d.Client.Do(ctx, http.MethodPost, protocol.PathDeviceToken, protocol.DeviceTokenRequest{DeviceCode: dc.DeviceCode}, &tr)
		if err == nil {
			if tr.AccessToken == "" {
				return nil, errors.New("server approved the login but sent no token")
			}
			return &tr, nil
		}
		var ae *APIError
		if !errors.As(err, &ae) {
			if ctx.Err() != nil {
				return nil, ctx.Err()
			}
			netFailures++
			if netFailures >= 5 {
				return nil, fmt.Errorf("poll login: %w", err)
			}
			continue
		}
		netFailures = 0
		switch ae.Code {
		case protocol.ErrAuthorizationPending:
		case protocol.ErrSlowDown:
			interval += 5 * time.Second
		case protocol.ErrAccessDenied:
			return nil, ErrAccessDenied
		case protocol.ErrExpiredToken:
			return nil, ErrExpired
		default:
			return nil, fmt.Errorf("poll login: %w", err)
		}
	}
}

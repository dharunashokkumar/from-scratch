package client

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"sync"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/protocol"
)

// fakeDevice answers the device endpoints; polls returns the error codes in
// order, then success (or a final error).
type fakeDevice struct {
	mu       sync.Mutex
	replies  []string // error codes; "" = success
	polls    int
	gotName  string
	gotCodes []string
}

func (f *fakeDevice) handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("POST "+protocol.PathDeviceCode, func(w http.ResponseWriter, r *http.Request) {
		var req protocol.DeviceCodeRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.mu.Lock()
		f.gotName = req.ClientName
		f.mu.Unlock()
		json.NewEncoder(w).Encode(protocol.DeviceCodeResponse{DeviceCode: "dev-123", UserCode: "ABCD-EFGH", VerificationURI: "/device", VerificationURIComplete: "/device?code=ABCD-EFGH", ExpiresIn: 600, Interval: 2})
	})
	mux.HandleFunc("POST "+protocol.PathDeviceToken, func(w http.ResponseWriter, r *http.Request) {
		var req protocol.DeviceTokenRequest
		_ = json.NewDecoder(r.Body).Decode(&req)
		f.mu.Lock()
		defer f.mu.Unlock()
		f.gotCodes = append(f.gotCodes, req.DeviceCode)
		i := f.polls
		f.polls++
		code := ""
		if i < len(f.replies) {
			code = f.replies[i]
		}
		if code != "" {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(protocol.ErrorResponse{Error: code})
			return
		}
		json.NewEncoder(w).Encode(protocol.TokenResponse{AccessToken: "tok-xyz", TokenType: "Bearer", User: protocol.Me{ID: 1, Email: "learner@example.com"}})
	})
	return mux
}

func runLogin(t *testing.T, replies []string) (*protocol.TokenResponse, []time.Duration, *fakeDevice, error) {
	t.Helper()
	f := &fakeDevice{replies: replies}
	srv := httptest.NewServer(f.handler())
	t.Cleanup(srv.Close)
	var sleeps []time.Duration
	var shown *protocol.DeviceCodeResponse
	dl := &DeviceLogin{
		Client:     New(srv.URL, "", "test"),
		ClientName: "test-cli",
		Show:       func(dc *protocol.DeviceCodeResponse) { shown = dc },
		Sleep: func(ctx context.Context, d time.Duration) error {
			sleeps = append(sleeps, d)
			return nil
		},
	}
	tr, err := dl.Run(context.Background())
	if shown == nil || shown.UserCode != "ABCD-EFGH" {
		t.Fatalf("code not shown: %+v", shown)
	}
	return tr, sleeps, f, err
}

func TestDeviceLoginPendingSlowDownSuccess(t *testing.T) {
	tr, sleeps, f, err := runLogin(t, []string{protocol.ErrAuthorizationPending, protocol.ErrSlowDown, protocol.ErrAuthorizationPending})
	if err != nil {
		t.Fatal(err)
	}
	if tr.AccessToken != "tok-xyz" || tr.User.Email != "learner@example.com" {
		t.Fatalf("%+v", tr)
	}
	want := []time.Duration{2 * time.Second, 2 * time.Second, 7 * time.Second, 7 * time.Second}
	if len(sleeps) != len(want) {
		t.Fatalf("sleeps %v want %v", sleeps, want)
	}
	for i := range want {
		if sleeps[i] != want[i] {
			t.Fatalf("sleeps %v want %v", sleeps, want)
		}
	}
	if f.gotName != "test-cli" || f.gotCodes[0] != "dev-123" {
		t.Fatalf("name %q codes %v", f.gotName, f.gotCodes)
	}
}

func TestDeviceLoginDenied(t *testing.T) {
	_, _, _, err := runLogin(t, []string{protocol.ErrAuthorizationPending, protocol.ErrAccessDenied})
	if !errors.Is(err, ErrAccessDenied) {
		t.Fatalf("got %v", err)
	}
}

func TestDeviceLoginExpired(t *testing.T) {
	_, _, _, err := runLogin(t, []string{protocol.ErrExpiredToken})
	if !errors.Is(err, ErrExpired) {
		t.Fatalf("got %v", err)
	}
}

func TestDeviceLoginLocalDeadline(t *testing.T) {
	f := &fakeDevice{replies: []string{protocol.ErrAuthorizationPending, protocol.ErrAuthorizationPending, protocol.ErrAuthorizationPending}}
	srv := httptest.NewServer(f.handler())
	defer srv.Close()
	now := time.Unix(0, 0)
	dl := &DeviceLogin{
		Client: New(srv.URL, "", "test"),
		Sleep:  func(ctx context.Context, d time.Duration) error { now = now.Add(5 * time.Minute); return nil },
		Now:    func() time.Time { return now },
	}
	if _, err := dl.Run(context.Background()); !errors.Is(err, ErrExpired) {
		t.Fatalf("got %v", err)
	}
}

func TestAPIErrorAndLessonPath(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer t" {
			w.WriteHeader(401)
			return
		}
		if r.URL.EscapedPath() != "/api/lessons/linux-files/lab" {
			w.WriteHeader(404)
			return
		}
		json.NewEncoder(w).Encode(protocol.LabSpec{ID: "linux-files-lab", Kind: "terminal"})
	}))
	defer srv.Close()
	s, err := New(srv.URL, "t", "x").LabSpec(context.Background(), "linux-files")
	if err != nil || s.ID != "linux-files-lab" || s.LessonID != "linux-files" {
		t.Fatalf("%+v %v", s, err)
	}
	_, err = New(srv.URL, "bad", "x").Me(context.Background())
	if !IsStatus(err, 401) {
		t.Fatalf("want 401, got %v", err)
	}
	if p := LessonPath(protocol.PathLessonLabFile, "a b", "main.cpp"); p != "/api/lessons/a%20b/files/main.cpp" {
		t.Fatal(p)
	}
}

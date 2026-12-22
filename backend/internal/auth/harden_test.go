package auth

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/mem"
)

const goodPW = "0123456789"

func fromIP(ip string) context.Context { return WithClientIP(context.Background(), ip) }

func TestWhoBecomesOwner(t *testing.T) {
	tests := []struct {
		name   string
		mode   string
		allow  bool
		first  store.Role
		second error // of the second sign-up
	}{
		{"first-only", RegistrationFirstOnly, false, store.RoleOwner, ErrRegistrationClosed},
		{"closed", RegistrationClosed, false, store.RoleOwner, ErrRegistrationClosed},
		{"open: a stranger stays a learner", RegistrationOpen, false, store.RoleLearner, nil},
		{"open with the flag", RegistrationOpen, true, store.RoleOwner, nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newSvc(t, Options{Registration: tc.mode, AllowOwnerSignup: tc.allow})
			_, u, err := s.Register(fromIP("1.1.1.1"), "a@x.dev", "A", goodPW)
			if err != nil || u.Role != tc.first {
				t.Fatalf("first: %+v %v, want role %s", u, err, tc.first)
			}
			_, u, err = s.Register(fromIP("1.1.1.1"), "b@x.dev", "B", goodPW)
			if !errors.Is(err, tc.second) {
				t.Fatalf("second: %v, want %v", err, tc.second)
			}
			if err == nil && u.Role != store.RoleLearner {
				t.Fatalf("second user is %s", u.Role)
			}
		})
	}
}

func TestFirstSignUpRace(t *testing.T) {
	s, _ := newSvc(t, Options{Registration: RegistrationOpen, AllowOwnerSignup: true})
	var owners atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, u, err := s.Register(fromIP("1.1.1.1"), fmt.Sprintf("u%d@x.dev", i), "", goodPW)
			if err != nil {
				t.Errorf("register: %v", err)
			} else if u.Role == store.RoleOwner {
				owners.Add(1)
			}
		}()
	}
	wg.Wait()
	if owners.Load() != 1 {
		t.Fatalf("%d owners, want 1", owners.Load())
	}
}

func TestRegisterRateLimit(t *testing.T) {
	clk := newClock()
	s, _ := newSvc(t, Options{Now: clk.Now, Registration: RegistrationOpen, RegisterAttempts: 3})
	reg := func(ip, email string) error {
		_, _, err := s.Register(fromIP(ip), email, "", goodPW)
		return err
	}
	for i := 0; i < 3; i++ {
		if err := reg("1.1.1.1", fmt.Sprintf("a%d@x.dev", i)); err != nil {
			t.Fatal(err)
		}
	}
	if err := reg("1.1.1.1", "a9@x.dev"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("4th from one IP: %v", err)
	}
	// One email from many IPs (probing whether it has an account).
	for i := 0; i < 5; i++ {
		if err := reg(fmt.Sprintf("2.2.2.%d", i), "a0@x.dev"); i > 0 && !errors.Is(err, ErrEmailTaken) && !errors.Is(err, ErrTooManyAttempts) {
			t.Fatalf("probe %d: %v", i, err)
		}
	}
	if err := reg("3.3.3.3", "a0@x.dev"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("probing one email: %v", err)
	}
	clk.Add(61 * time.Minute)
	if err := reg("1.1.1.1", "a9@x.dev"); err != nil {
		t.Fatalf("after an hour: %v", err)
	}
}

func TestLoginLimitsPerIPAndPerEmail(t *testing.T) {
	s, _ := newSvc(t, Options{Registration: RegistrationOpen, LoginAttempts: 2}) // 10 per IP, 20 per email
	if _, _, err := s.Register(fromIP("9.9.9.9"), "a@x.dev", "", goodPW); err != nil {
		t.Fatal(err)
	}
	login := func(ip, email, pw string) error { _, _, err := s.Login(fromIP(ip), email, pw); return err }
	for i := 0; i < 10; i++ {
		if err := login("1.1.1.1", fmt.Sprintf("n%d@x.dev", i), "wrongwrong"); !errors.Is(err, ErrBadCredentials) {
			t.Fatalf("spray %d: %v", i, err)
		}
	}
	if err := login("1.1.1.1", "a@x.dev", goodPW); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("one IP, many emails: %v", err)
	}
	for i := 0; i < 20; i++ {
		if err := login(fmt.Sprintf("2.2.2.%d", i), "a@x.dev", "wrongwrong"); !errors.Is(err, ErrBadCredentials) {
			t.Fatalf("botnet %d: %v", i, err)
		}
	}
	if err := login("3.3.3.3", "a@x.dev", "wrongwrong"); !errors.Is(err, ErrTooManyAttempts) {
		t.Fatalf("many IPs, one email: %v", err)
	}
}

// Good passwords never use up the allowance of a shared (college) IP.
func TestLoginSuccessIsNotCounted(t *testing.T) {
	s, _ := newSvc(t, Options{Registration: RegistrationOpen, LoginAttempts: 1})
	if _, _, err := s.Register(fromIP("1.1.1.1"), "a@x.dev", "", goodPW); err != nil {
		t.Fatal(err)
	}
	for i := 0; i < 20; i++ {
		if _, _, err := s.Login(fromIP("1.1.1.1"), "a@x.dev", goodPW); err != nil {
			t.Fatalf("login %d: %v", i, err)
		}
	}
}

// A parallel burst must not get more guesses than the limit.
func TestLoginBurst(t *testing.T) {
	s, _ := newSvc(t, Options{LoginAttempts: 3})
	if _, _, err := s.Register(fromIP("1.1.1.1"), "a@x.dev", "", goodPW); err != nil {
		t.Fatal(err)
	}
	var guesses atomic.Int32
	var wg sync.WaitGroup
	for i := 0; i < 20; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if _, _, err := s.Login(fromIP("1.1.1.1"), "a@x.dev", "wrongwrong"); errors.Is(err, ErrBadCredentials) {
				guesses.Add(1)
			}
		}()
	}
	wg.Wait()
	if guesses.Load() != 3 {
		t.Fatalf("%d guesses got through, want 3", guesses.Load())
	}
}

func TestHashSlotsAreBounded(t *testing.T) {
	for i := 0; i < hashSlots; i++ {
		if err := acquireHash(context.Background()); err != nil {
			t.Fatal(err)
		}
	}
	defer func() {
		for i := 0; i < hashSlots; i++ {
			releaseHash()
		}
	}()
	// All slots taken: maxHashWait callers may wait, the next is refused at once.
	ctx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for i := 0; i < maxHashWait; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := acquireHash(ctx); !errors.Is(err, context.Canceled) {
				t.Errorf("waiting caller: %v", err)
			}
		}()
	}
	for hashWaiting.Load() < maxHashWait {
		time.Sleep(time.Millisecond)
	}
	if err := acquireHash(context.Background()); !errors.Is(err, ErrBusy) {
		t.Fatalf("queue full: %v", err)
	}
	cancel()
	wg.Wait()
	if n := hashWaiting.Load(); n != 0 {
		t.Fatalf("%d still counted as waiting", n)
	}
}

func TestChangePassword(t *testing.T) {
	ctx := fromIP("1.1.1.1")
	s, st := newSvc(t, Options{LoginAttempts: 3})
	here, u, err := s.Register(ctx, "a@x.dev", "", goodPW)
	if err != nil {
		t.Fatal(err)
	}
	other, _, err := s.Login(ctx, "a@x.dev", goodPW)
	if err != nil {
		t.Fatal(err)
	}
	const next = "a much better one"
	for _, tc := range []struct {
		current, next string
		want          error
	}{
		{"wrongwrong", next, ErrBadCredentials},
		{strings.Repeat("x", 2000), next, ErrBadCredentials},
		{goodPW, "short", ErrWeakPassword},
		{goodPW, strings.Repeat("x", 2000), ErrPasswordTooLong},
		{goodPW, goodPW, ErrSamePassword},
	} {
		if err := s.ChangePassword(ctx, u.ID, here, tc.current, tc.next); !errors.Is(err, tc.want) {
			t.Errorf("%.12q -> %.12q: %v, want %v", tc.current, tc.next, err, tc.want)
		}
	}
	if err := s.ChangePassword(ctx, u.ID, here, goodPW, next); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SessionUser(ctx, HashToken(here), time.Now()); err != nil {
		t.Errorf("this browser was signed out: %v", err)
	}
	if _, err := st.SessionUser(ctx, HashToken(other), time.Now()); !errors.Is(err, store.ErrNotFound) {
		t.Errorf("the other browser is still signed in: %v", err)
	}
	if _, _, err := s.Login(ctx, "a@x.dev", goodPW); !errors.Is(err, ErrBadCredentials) {
		t.Errorf("old password: %v", err)
	}
	if _, _, err := s.Login(ctx, "a@x.dev", next); err != nil {
		t.Errorf("new password: %v", err)
	}
	// Guessing the current password from a stolen session is limited.
	for i := 0; i < 3; i++ {
		err = s.ChangePassword(ctx, u.ID, here, "wrongwrong", goodPW)
	}
	if !errors.Is(err, ErrTooManyAttempts) {
		t.Errorf("guessing: %v", err)
	}
}

func TestCreateUserCommand(t *testing.T) {
	ctx := context.Background()
	st := mem.New()
	s := NewService(st, Options{})
	pw, u, err := s.CreateUser(ctx, "Owner@x.dev", "O", true)
	if err != nil || u.Role != store.RoleOwner || len(pw) != 24 {
		t.Fatalf("owner: %+v %v", u, err)
	}
	if _, _, err := s.CreateUser(ctx, "two@x.dev", "T", true); !errors.Is(err, store.ErrOwnerExists) {
		t.Fatalf("second owner: %v", err)
	}
	if _, _, err := s.CreateUser(ctx, "owner@x.dev", "T", false); !errors.Is(err, ErrEmailTaken) {
		t.Fatalf("same email: %v", err)
	}
	if _, u, err := s.CreateUser(ctx, "l@x.dev", "L", false); err != nil || u.Role != store.RoleLearner {
		t.Fatalf("learner: %+v %v", u, err)
	}
	if _, _, err := s.Login(ctx, "owner@x.dev", pw); err != nil {
		t.Fatalf("login with the printed password: %v", err)
	}
}

func TestClientIP(t *testing.T) {
	tests := []struct {
		name  string
		trust bool
		cf    string
		xff   []string
		want  string
	}{
		{"headers ignored without trust", false, "6.6.6.6", []string{"7.7.7.7"}, "10.0.0.1"},
		{"cloudflare header", true, "6.6.6.6", []string{"7.7.7.7"}, "6.6.6.6"},
		{"cloudflare v6", true, "2001:DB8::1", nil, "2001:db8::1"},
		{"garbage header", true, "not-an-ip", nil, "10.0.0.1"},
		{"last forwarded hop wins", true, "", []string{"1.2.3.4, 7.7.7.7"}, "7.7.7.7"},
		{"last of several headers", true, "", []string{"1.2.3.4", "8.8.8.8"}, "8.8.8.8"},
		{"no headers", true, "", nil, "10.0.0.1"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, _ := newSvc(t, Options{TrustProxy: tc.trust})
			r := httptest.NewRequest("GET", "/", nil)
			r.RemoteAddr = "10.0.0.1:1234"
			if tc.cf != "" {
				r.Header.Set("CF-Connecting-IP", tc.cf)
			}
			for _, v := range tc.xff {
				r.Header.Add("X-Forwarded-For", v)
			}
			if got := s.ClientIP(r); got != tc.want {
				t.Fatalf("got %s, want %s", got, tc.want)
			}
		})
	}
}

func TestIPKey(t *testing.T) {
	for in, want := range map[string]string{
		"1.2.3.4":              "1.2.3.4",
		"::ffff:1.2.3.4":       "1.2.3.4",
		"2001:db8:1:2:3:4:5:6": "2001:db8:1:2::/64",
		"2001:db8:1:2:ffff::1": "2001:db8:1:2::/64",
		"":                     "",
	} {
		if got := IPKey(in); got != want {
			t.Errorf("IPKey(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestLimitDeviceCodes(t *testing.T) {
	s, _ := newSvc(t, Options{})
	h := s.LimitDeviceCodes(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	hit := func(method, path, addr string) int {
		r := httptest.NewRequest(method, path, nil)
		r.RemoteAddr = addr
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		return w.Code
	}
	for i := 0; i < 30; i++ {
		if c := hit("POST", "/api/device/code", "1.1.1.1:1"); c != 204 {
			t.Fatalf("call %d: %d", i, c)
		}
	}
	if c := hit("POST", "/api/device/code", "1.1.1.1:2"); c != 429 {
		t.Fatalf("31st call: %d", c)
	}
	if c := hit("POST", "/api/device/code", "2.2.2.2:1"); c != 204 {
		t.Fatalf("other IP: %d", c)
	}
	if c := hit("POST", "/api/device/token", "1.1.1.1:1"); c != 204 {
		t.Fatalf("polling must not be limited here: %d", c)
	}
}

func TestPurgeExpired(t *testing.T) {
	ctx := context.Background()
	clk := newClock()
	s, st := newSvc(t, Options{Now: clk.Now, SessionTTL: time.Hour})
	tok, _, err := s.Register(ctx, "a@x.dev", "", goodPW)
	if err != nil {
		t.Fatal(err)
	}
	start := clk.Now()
	clk.Add(26 * time.Hour)
	if err := s.PurgeExpired(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := st.SessionUser(ctx, HashToken(tok), start); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("expired session row kept: %v", err)
	}
}

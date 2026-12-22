package game

import (
	"testing"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// base is a Monday.
var base = civilOf(time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC))

// daysOf turns "x.xx" into days with XP: x at base, nothing the day after, ...
func daysOf(pattern string) (out []store.XPDay) {
	for i, c := range pattern {
		if c == 'x' {
			out = append(out, store.XPDay{Day: (base + civil(i)).utc(), XP: 10})
		}
	}
	return out
}

func TestStreak(t *testing.T) {
	t.Parallel()
	// The last character of each pattern is today.
	for _, tc := range []struct {
		name, pattern string
		streak, best  int
	}{
		{"nothing yet", ".", 0, 0},
		{"first day", "x", 1, 1},
		{"today still open", "xx.", 2, 2},
		{"three days", "xxx", 3, 3},
		{"yesterday forgiven, today open", "xx..", 2, 2},
		{"yesterday forgiven, today done", "xx.x", 3, 3},
		{"two missed days end it", "xx...", 0, 2},
		{"two missed days, new start", "xxx..x", 1, 3},
		{"second miss inside 7 days", "x.xx.x", 1, 3},
		{"second miss inside 7 days, today open", "x.xx..", 0, 3},
		{"misses 6 days apart", "x.xxxxx.x", 1, 6},
		{"misses 7 days apart", "x.xxxxxx.x", 8, 8},
		{"best stays after a break", "xxxxx....xx", 2, 5},
		{"long ago", "xx............", 0, 2},
	} {
		r := runOf(daysOf(tc.pattern), base+civil(len(tc.pattern)-1))
		if r.Streak != tc.streak || r.Best != tc.best {
			t.Errorf("%s (%s): streak %d best %d, want %d and %d", tc.name, tc.pattern, r.Streak, r.Best, tc.streak, tc.best)
		}
	}
}

func TestStreakClock(t *testing.T) {
	t.Parallel()
	// Moved west: the newest XP day is "tomorrow". It still counts.
	if r := runOf(daysOf("xxx"), base+1); r.Streak != 3 {
		t.Errorf("tomorrow's day: streak %d, want 3", r.Streak)
	}
	// A wrong clock wrote a day far ahead: ignored.
	if r := runOf(daysOf("xx......x"), base+1); r.Streak != 2 || r.Best != 2 {
		t.Errorf("future day: %d/%d, want 2/2", r.Streak, r.Best)
	}
}

func TestWeek(t *testing.T) {
	t.Parallel()
	loc, _ := zone("Asia/Kolkata")
	states := func(pattern string, today int) (out string) {
		for _, d := range runOf(daysOf(pattern), base+civil(today)).week(base+civil(today), loc) {
			out += d.State + " "
		}
		return out
	}
	for _, tc := range []struct {
		pattern string
		today   int
		want    string
	}{
		{"", 0, "today future future future future future future "},
		{"", 3, "before before before today future future future "},
		{"..x", 3, "before before done today future future future "},
		{"x.xx", 4, "done rest done done today future future "},
		{"x..x", 6, "done missed missed done missed missed today "},
		{"xxxxxxx", 6, "done done done done done done done "},
		{"xxxxxxxx.x", 9, "done rest done future future future future "},
	} {
		if got := states(tc.pattern, tc.today); got != tc.want {
			t.Errorf("%q on day %d:\n got %s\nwant %s", tc.pattern, tc.today, got, tc.want)
		}
	}
	w := runOf(nil, base+6).week(base+6, loc)
	if len(w) != 7 || w[0].Date.Weekday() != time.Monday || w[0].Date.Hour() != 0 || w[6].Date.Weekday() != time.Sunday || w[6].State != DayToday {
		t.Errorf("Sunday's week = %+v", w)
	}
}

func TestZoneAndMidnight(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		want string
		ok   bool
	}{
		{"Asia/Kolkata", "Asia/Kolkata", true},
		{"America/New_York", "America/New_York", true},
		{"UTC", "UTC", true},
		{"", DefaultTimezone, false},
		{"Local", DefaultTimezone, false},
		{"Mars/Base", DefaultTimezone, false},
		{"../../etc/passwd", DefaultTimezone, false},
	} {
		if l, ok := zone(tc.name); l.String() != tc.want || ok != tc.ok {
			t.Errorf("zone(%q) = %s, %v", tc.name, l, ok)
		}
	}
	ist, _ := zone("Asia/Kolkata")
	ny, _ := zone("America/New_York")
	at := time.Date(2026, 12, 21, 18, 29, 59, 0, time.UTC) // 23:59:59 in India
	if d := civilOf(at.In(ist)); d != base {
		t.Errorf("one second before midnight: day %d, want %d", d, base)
	}
	if d := civilOf(at.Add(time.Second).In(ist)); d != base+1 {
		t.Errorf("midnight: day %d, want %d", d, base+1)
	}
	if d := civilOf(at.Add(time.Second).In(ny)); d != base {
		t.Errorf("same moment in New York: day %d, want %d", d, base)
	}
}

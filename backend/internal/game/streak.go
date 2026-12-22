package game

import (
	"time"
	_ "time/tzdata" // the server image may have no zoneinfo files

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// DefaultTimezone is used when the learner's timezone is missing or unknown.
const DefaultTimezone = "Asia/Kolkata"

// restEvery: one missed day in any 7 is forgiven.
const restEvery = 7

// Day states of the week strip.
const (
	DayDone   = "done"
	DayRest   = "rest"   // missed, but forgiven
	DayMissed = "missed" // missed after the learner had started
	DayToday  = "today"  // today, no XP yet
	DayFuture = "future"
	DayBefore = "before" // before the learner's first day: nothing was missed
)

// civil is a calendar date as days since 1970-01-01, free of timezones.
type civil int

func civilOf(t time.Time) civil {
	y, m, d := t.Date()
	return civil(time.Date(y, m, d, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

// utc is midnight UTC of the date: how the store keeps a day.
func (c civil) utc() time.Time { return time.Unix(int64(c)*86400, 0).UTC() }

// in is the start of the date in loc.
func (c civil) in(loc *time.Location) time.Time {
	y, m, d := c.utc().Date()
	return time.Date(y, m, d, 0, 0, 0, 0, loc)
}

// monday is the first day of c's week. 1970-01-01 was a Thursday.
func (c civil) monday() civil { return c - (c+3)%7 }

// zone loads an IANA timezone; ok is false when it fell back to the default.
func zone(name string) (loc *time.Location, ok bool) {
	if name != "" && name != "Local" && len(name) <= 64 {
		if l, err := time.LoadLocation(name); err == nil {
			return l, true
		}
	}
	l, err := time.LoadLocation(DefaultTimezone)
	if err != nil { // cannot happen with the embedded database
		l = time.FixedZone(DefaultTimezone, 5*3600+1800)
	}
	return l, false
}

// run is the streak history worked out from the days with XP.
type run struct {
	Streak  int
	Best    int
	first   civil          // first day with XP; only valid when started
	last    civil          // newest day with XP
	started bool           // any XP at all
	xp      map[civil]int  // XP per day
	rest    map[civil]bool // forgiven days
	reached map[int]civil  // streak length -> first day it was reached
}

// runOf walks the days from old to new. A streak counts days with XP. A single
// missed day is forgiven when no other day was forgiven in the 6 days before
// it; a forgiven day keeps the streak alive but adds nothing. Walking forward
// keeps history stable: a rest day never turns into something else later,
// except that two missed days in a row end the streak.
//
// Today is never "missed": it is still open. Days after tomorrow are ignored
// (a wrong clock); tomorrow itself is possible after moving to a timezone
// further west and counts as the newest day.
func runOf(days []store.XPDay, today civil) run {
	r := run{xp: map[civil]int{}, rest: map[civil]bool{}, reached: map[int]civil{}}
	var lastRest civil
	forgive := func(d civil) bool {
		if len(r.rest) > 0 && d-lastRest < restEvery {
			return false
		}
		r.rest[d], lastRest = true, d
		return true
	}
	for _, x := range days { // oldest first, one entry per day
		d := civilOf(x.Day)
		if x.XP <= 0 || d > today+1 {
			continue
		}
		r.xp[d] = x.XP
		switch gap := d - r.last - 1; {
		case !r.started:
			r.started, r.first, r.Streak = true, d, 1
		case gap == 0, gap == 1 && forgive(r.last+1):
			r.Streak++
		default:
			r.Streak = 1
		}
		r.last = d
		if r.Streak > r.Best {
			r.Best = r.Streak
			r.reached[r.Best] = d
		}
	}
	if !r.started {
		return r
	}
	// Whole days between the newest day with XP and today are missed.
	switch missed := today - r.last - 1; {
	case missed <= 0:
	case missed == 1 && forgive(r.last+1):
	default:
		r.Streak = 0
	}
	return r
}

// week is Monday to Sunday of today's week.
func (r run) week(today civil, loc *time.Location) []Day {
	out := make([]Day, 0, 7)
	for d := today.monday(); len(out) < 7; d++ {
		x := Day{Date: d.in(loc), XP: r.xp[d]}
		switch {
		case x.XP > 0:
			x.State = DayDone
		case d == today:
			x.State = DayToday
		case d > today:
			x.State = DayFuture
		case !r.started || d < r.first:
			x.State = DayBefore
		case r.rest[d]:
			x.State = DayRest
		default:
			x.State = DayMissed
		}
		out = append(out, x)
	}
	return out
}

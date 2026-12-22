package web

import (
	"errors"
	"net/http"
	"strconv"
	"strings"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// States of a node, a unit and a track on the map. Nothing is ever locked:
// "todo" only means that something else is suggested first.
const (
	stDone = "done"
	stNow  = "now"
	stTodo = "todo"
)

// node is one round button on the map: a part of a lesson.
type node struct {
	Part  *content.Part
	URL   string
	State string
}

// unit is one lesson on the map.
type unit struct {
	L     *content.Lesson
	N     int // 1-based position in the track
	Hue   int // 0..3, the banner colour
	State string
	Crown bool // lab passed
	Nodes []node
	Done  int // parts that count, done
	Total int // parts that count
}

const hues = 4

func newUnit(l *content.Lesson, n int, sum *game.Summary) unit {
	u := unit{L: l, N: n, Hue: (n - 1) % hues, State: stTodo, Crown: sum.Crowned[l.ID]}
	next := ""
	if sum.Next != nil && sum.Next.Lesson != nil && sum.Next.Part != nil && sum.Next.Lesson.ID == l.ID {
		next = sum.Next.Part.ID
		u.State = stNow
	}
	for i := range l.Parts {
		p := &l.Parts[i]
		nd := node{Part: p, URL: partURL(l, p), State: stTodo}
		switch {
		case sum.PartsDone[l.ID][p.ID] || (p.Kind == content.PartDo && u.Crown):
			nd.State = stDone
		case p.ID == next:
			nd.State = stNow
		}
		if !p.Optional {
			u.Total++
			if nd.State == stDone {
				u.Done++
			}
		}
		u.Nodes = append(u.Nodes, nd)
	}
	if sum.UnitsDone[l.ID] {
		u.State = stDone
		u.Done = u.Total
	}
	return u
}

// first is the part to open when somebody presses the unit's own button.
func (u unit) First() *node {
	for i := range u.Nodes {
		if u.Nodes[i].State != stDone && !u.Nodes[i].Part.Optional {
			return &u.Nodes[i]
		}
	}
	if len(u.Nodes) > 0 {
		return &u.Nodes[0]
	}
	return nil
}

// trackCard is a track with the learner's progress.
type trackCard struct {
	Track *content.Track
	Done  int
	Total int
	Pct   int
	Now   bool
}

func newTrackCard(t *content.Track, sum *game.Summary) trackCard {
	c := trackCard{Track: t, Total: len(t.Lessons)}
	for _, l := range t.Lessons {
		if sum.UnitsDone[l.ID] {
			c.Done++
		}
	}
	c.Pct = pct(c.Done, c.Total)
	c.Now = sum.Next != nil && sum.Next.Track != nil && sum.Next.Track.ID == t.ID
	return c
}

type sectionCard struct {
	Title  string
	Tracks []trackCard
}

func pathSections(p *content.Path, sum *game.Summary) []sectionCard {
	var out []sectionCard
	if p == nil {
		return nil
	}
	for _, s := range p.Sections {
		sc := sectionCard{Title: s.Title}
		for _, t := range s.Tracks {
			sc.Tracks = append(sc.Tracks, newTrackCard(t, sum))
		}
		out = append(out, sc)
	}
	return out
}

func (s *Server) path(r *http.Request, id string) *content.Path {
	ps := s.libFor(r).Paths
	for _, p := range ps {
		if p.ID == id {
			return p
		}
	}
	if len(ps) > 0 {
		return ps[0]
	}
	return nil
}

type homeData struct {
	S         *game.Summary
	Path      *content.Path
	Section   string // section of the path the shown track is in
	Track     *trackCard
	Units     []unit
	Sections  []sectionCard
	Next      *node // the one next step, nil when the path is finished
	NextUnit  *unit
	GoalPct   int
	Left      int // XP missing for today's goal
	FirstDay  bool
	Connected bool
	Plan      *store.Plan // nil = none yet
	CSRF      string
}

func (s *Server) home(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	if u == nil {
		s.landing(w, r)
		return
	}
	ctx := r.Context()
	sum, err := s.d.Game.Summary(ctx, u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if !sum.Prefs.Onboarded && sum.XPTotal == 0 {
		seeOther(w, r, "/welcome")
		return
	}
	v := s.newView(r, "Learn", nil)
	d := &homeData{S: sum, Path: s.path(r, sum.Prefs.PathID), GoalPct: pct(sum.XPToday, sum.Prefs.DailyXP),
		Left: max(0, sum.Prefs.DailyXP-sum.XPToday), FirstDay: sum.XPTotal == 0, CSRF: v.CSRF}
	d.Sections = pathSections(d.Path, sum)

	var t *content.Track
	if id := r.URL.Query().Get("track"); id != "" {
		t = s.track(r, id)
	}
	if t == nil && sum.Next != nil {
		t = sum.Next.Track
	}
	if t == nil && len(d.Sections) > 0 && len(d.Sections[0].Tracks) > 0 {
		t = d.Sections[0].Tracks[0].Track
	}
	if t != nil {
		c := newTrackCard(t, sum)
		d.Track = &c
		for _, sec := range d.Sections {
			for _, x := range sec.Tracks {
				if x.Track.ID == t.ID {
					d.Section = sec.Title
				}
			}
		}
		for i, l := range t.Lessons {
			d.Units = append(d.Units, newUnit(l, i+1, sum))
		}
	}
	if n := sum.Next; n != nil && n.Lesson != nil && n.Part != nil {
		pos := 1
		if n.Track != nil {
			for i, l := range n.Track.Lessons {
				if l.ID == n.Lesson.ID {
					pos = i + 1
				}
			}
		}
		un := newUnit(n.Lesson, pos, sum)
		d.NextUnit = &un
		for i := range un.Nodes {
			if un.Nodes[i].Part.ID == n.Part.ID {
				d.Next = &un.Nodes[i]
			}
		}
	}
	if d.Connected, err = s.connected(r, u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	if p, err := s.d.Store.GetPlan(ctx, u.ID); err == nil {
		d.Plan = p
	} else if !errors.Is(err, store.ErrNotFound) {
		s.fail(w, r, err)
		return
	}
	v.D = d
	s.render(w, r, http.StatusOK, "home", v)
}

// connected reports whether an AI tutor or the command line tool has used
// this account.
func (s *Server) connected(r *http.Request, userID int64) (bool, error) {
	ts, err := s.d.Store.ListAPITokens(r.Context(), userID)
	if err != nil {
		return false, err
	}
	for _, t := range ts {
		if t.RevokedAt == nil && t.LastUsedAt != nil {
			return true, nil
		}
	}
	apps, err := s.connectedApps(r)
	return len(apps) > 0, err
}

func (s *Server) dismissMessage(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil {
		s.notFound(w, r)
		return
	}
	if err := s.d.Game.DismissMessage(r.Context(), auth.UserFrom(r.Context()).ID, id); err != nil {
		s.fail(w, r, err)
		return
	}
	if isHX(r) {
		writeHTML(w, http.StatusOK, nil)
		return
	}
	seeOther(w, r, "/")
}

// ---- landing (signed out) ----

type landingData struct {
	Lessons int
	Parts   int
	Minutes int // of the first part
	Paths   []*content.Path
	Sample  *exView
}

func (s *Server) landing(w http.ResponseWriter, r *http.Request) {
	d := &landingData{Paths: s.lib().Paths, Sample: s.sampleExercise()}
	for _, l := range s.lib().AllLessons() {
		d.Lessons++
		d.Parts += len(l.Parts)
	}
	if l := s.firstLesson(); l != nil {
		d.Minutes = l.Parts[0].Minutes
	}
	s.render(w, r, http.StatusOK, "landing", s.newView(r, "", d))
}

// ---- library ----

type libraryData struct {
	Paths    []*content.Path
	Path     *content.Path
	Mine     bool // Path is the learner's own goal
	Sections []sectionCard
	Others   []trackCard // tracks that are not on this path
	Signed   bool
}

func (s *Server) tracksPage(w http.ResponseWriter, r *http.Request) {
	sum, err := s.summaryOrEmpty(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	want := r.URL.Query().Get("path")
	if want == "" {
		want = sum.Prefs.PathID
	}
	d := &libraryData{Paths: s.lib().Paths, Path: s.path(r, want), Signed: auth.UserFrom(r.Context()) != nil}
	d.Sections = pathSections(d.Path, sum)
	on := map[string]bool{}
	for _, sec := range d.Sections {
		for _, t := range sec.Tracks {
			on[t.Track.ID] = true
		}
	}
	for _, t := range s.lib().Tracks {
		if !on[t.ID] && len(t.Lessons) > 0 {
			d.Others = append(d.Others, newTrackCard(t, sum))
		}
	}
	d.Mine = d.Signed && d.Path != nil && d.Path.ID == sum.Prefs.PathID
	s.render(w, r, http.StatusOK, "tracks", s.newView(r, "Library", d))
}

// summaryOrEmpty is the learner's summary, or an empty one when signed out.
func (s *Server) summaryOrEmpty(r *http.Request) (*game.Summary, error) {
	if u := auth.UserFrom(r.Context()); u != nil {
		return s.d.Game.Summary(r.Context(), u.ID)
	}
	return &game.Summary{}, nil
}

type trackData struct {
	T      trackCard
	Units  []unit
	Signed bool
}

func (s *Server) trackPage(w http.ResponseWriter, r *http.Request) {
	t := s.track(r, r.PathValue("track"))
	if t == nil {
		s.notFound(w, r)
		return
	}
	sum, err := s.summaryOrEmpty(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d := &trackData{T: newTrackCard(t, sum), Signed: auth.UserFrom(r.Context()) != nil}
	for i, l := range t.Lessons {
		d.Units = append(d.Units, newUnit(l, i+1, sum))
	}
	s.render(w, r, http.StatusOK, "track", s.newView(r, t.Title, d))
}

// ---- one lesson: its parts ----

type overviewData struct {
	U       unit
	Track   *content.Track
	Of      int
	Missing []*content.Lesson
	Next    *content.Lesson
	Minutes int
}

func (s *Server) lessonPage(w http.ResponseWriter, r *http.Request) {
	l := s.lesson(r, r.PathValue("id"))
	if l == nil {
		s.notFound(w, r)
		return
	}
	u := auth.UserFrom(r.Context())
	sum, err := s.d.Game.Summary(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	pm, err := s.progressOf(r.Context(), u)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d := &overviewData{Track: s.track(r, l.Track), Missing: s.missingPrereqs(r, l, pm)}
	pos := 1
	if d.Track != nil {
		d.Of = len(d.Track.Lessons)
		for i, x := range d.Track.Lessons {
			if x.ID == l.ID {
				pos = i + 1
				if i+1 < d.Of {
					d.Next = d.Track.Lessons[i+1]
				}
			}
		}
	}
	d.U = newUnit(l, pos, sum)
	for _, p := range l.Parts {
		if !p.Optional {
			d.Minutes += p.Minutes
		}
	}
	s.render(w, r, http.StatusOK, "lesson", s.newView(r, l.Title, d))
}

// firstName is what the site calls the learner.
func firstName(u *store.User) string {
	if u == nil {
		return ""
	}
	if f := strings.Fields(u.Name); len(f) > 0 {
		return f[0]
	}
	return ""
}

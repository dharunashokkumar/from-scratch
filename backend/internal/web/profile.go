package web

import (
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strconv"
	"strings"
	"time"

	"github.com/dharunashokkumar/from-scratch/backend/internal/auth"
	"github.com/dharunashokkumar/from-scratch/backend/internal/content"
	"github.com/dharunashokkumar/from-scratch/backend/internal/game"
	"github.com/dharunashokkumar/from-scratch/backend/internal/learn"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
)

// goalChoice is one daily goal with a plain word for it.
type goalChoice struct {
	XP    int
	Name  string
	Means string
}

// One part is worth 10 XP.
var goalChoices = []goalChoice{
	{10, "Easy", "1 part a day, about 5 minutes"},
	{20, "Steady", "2 parts a day, about 10 minutes"},
	{30, "Serious", "3 parts a day, about 15 minutes"},
	{50, "Placement soon", "5 parts a day, about 25 minutes"},
}

type prefsForm struct {
	P     game.Prefs
	Paths []*content.Path
	Goals []goalChoice
	Error string
	Saved bool
}

func (s *Server) prefsForm(r *http.Request) (*prefsForm, error) {
	p, err := s.d.Game.Prefs(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		return nil, err
	}
	if x := s.path(r, p.PathID); x != nil { // the stored path may be gone
		p.PathID = x.ID
	}
	return &prefsForm{P: p, Paths: s.lib().Paths, Goals: goalChoices}, nil
}

// readPrefs overlays the posted fields on the stored preferences.
func readPrefs(r *http.Request, p game.Prefs) game.Prefs {
	set := func(name string, dst *string) {
		if _, ok := r.PostForm[name]; ok {
			*dst = strings.TrimSpace(r.PostForm.Get(name))
		}
	}
	set("path", &p.PathID)
	set("experience", &p.Experience)
	set("timezone", &p.Timezone)
	set("remind", &p.RemindAt)
	if n, err := strconv.Atoi(r.PostFormValue("goal")); err == nil {
		p.DailyXP = n
	}
	return p
}

// savePrefs stores p. problem is a message for the learner, "" when saved.
func (s *Server) savePrefs(r *http.Request, p game.Prefs) (problem string, err error) {
	err = s.d.Game.SavePrefs(r.Context(), auth.UserFrom(r.Context()).ID, p)
	var inv *game.InvalidError
	if errors.As(err, &inv) {
		return strings.ToUpper(inv.Msg[:1]) + inv.Msg[1:] + ".", nil
	}
	return "", err
}

func (s *Server) welcomePage(w http.ResponseWriter, r *http.Request) {
	f, err := s.prefsForm(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	v := s.newView(r, "Welcome", f)
	v.Shell = shellFocus
	s.render(w, r, http.StatusOK, "welcome", v)
}

func (s *Server) welcomePost(w http.ResponseWriter, r *http.Request) {
	f, err := s.prefsForm(r)
	if err == nil {
		err = r.ParseForm()
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f.P = readPrefs(r, f.P)
	f.P.Onboarded = true
	if f.Error, err = s.savePrefs(r, f.P); err != nil {
		s.fail(w, r, err)
		return
	}
	if f.Error != "" {
		v := s.newView(r, "Welcome", f)
		v.Shell = shellFocus
		s.render(w, r, http.StatusBadRequest, "welcome", v)
		return
	}
	// Straight into the first part: the best explanation of the site.
	sum, err := s.d.Game.Summary(r.Context(), auth.UserFrom(r.Context()).ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	if n := sum.Next; n != nil && n.Lesson != nil && n.Part != nil && sum.XPTotal == 0 {
		seeOther(w, r, partURL(n.Lesson, n.Part))
		return
	}
	seeOther(w, r, "/")
}

func (s *Server) settingsPage(w http.ResponseWriter, r *http.Request) {
	f, err := s.prefsForm(r)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f.Saved = r.URL.Query().Get("saved") == "1"
	s.render(w, r, http.StatusOK, "settings", s.newView(r, "Settings", f))
}

func (s *Server) settingsPost(w http.ResponseWriter, r *http.Request) {
	f, err := s.prefsForm(r)
	if err == nil {
		err = r.ParseForm()
	}
	if err != nil {
		s.fail(w, r, err)
		return
	}
	f.P = readPrefs(r, f.P)
	if f.Error, err = s.savePrefs(r, f.P); err != nil {
		s.fail(w, r, err)
		return
	}
	if f.Error != "" {
		s.render(w, r, http.StatusBadRequest, "settings", s.newView(r, "Settings", f))
		return
	}
	seeOther(w, r, "/settings?saved=1")
}

// reminderICS is a daily calendar event at the learner's reminder time. The
// time has no zone on purpose: the calendar shows it in the phone's own.
func (s *Server) reminderICS(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	p, err := s.d.Game.Prefs(r.Context(), u.ID)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	at, err := time.Parse("15:04", p.RemindAt)
	if err != nil {
		seeOther(w, r, "/settings")
		return
	}
	loc, err := time.LoadLocation(p.Timezone)
	if err != nil {
		loc = time.UTC
	}
	day := s.now().In(loc).Format("20060102")
	link := s.d.BaseURL + "/"
	lines := []string{
		"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//from-scratch//reminder//EN", "CALSCALE:GREGORIAN",
		"BEGIN:VEVENT",
		fmt.Sprintf("UID:daily-%d@from-scratch", u.ID),
		"DTSTAMP:" + s.now().UTC().Format("20060102T150405Z"),
		"DTSTART:" + day + "T" + at.Format("1504") + "00",
		"DURATION:PT15M",
		"RRULE:FREQ=DAILY",
		"SUMMARY:Learn one part on from-scratch",
		"DESCRIPTION:Open " + link + " and press Continue.",
		"URL:" + link,
		"BEGIN:VALARM", "ACTION:DISPLAY", "DESCRIPTION:Learn one part on from-scratch", "TRIGGER:PT0M", "END:VALARM",
		"END:VEVENT", "END:VCALENDAR", "",
	}
	w.Header().Set("Content-Type", "text/calendar; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="from-scratch-reminder.ics"`)
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(strings.Join(lines, "\r\n")))
}

// ---- me ----

type resultRow struct {
	At       time.Time
	Lesson   *content.Lesson
	LessonID string
	Kind     string // quiz | lab
	Summary  string
	Passed   bool
}

type meData struct {
	S           *game.Summary
	Badges      []game.Badge
	Units       int
	Parts       int
	Skills      []store.Skill
	Results     []resultRow
	Jobs        []store.Job
	AgentOnline bool
}

func (s *Server) mePage(w http.ResponseWriter, r *http.Request) {
	u := auth.UserFrom(r.Context())
	ctx := r.Context()
	d := &meData{AgentOnline: s.d.Jobs.AgentOnline(u.ID)}
	var err error
	if d.S, err = s.d.Game.Summary(ctx, u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	if d.Badges, err = s.d.Game.Badges(ctx, u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	d.Units = len(d.S.UnitsDone)
	for _, ps := range d.S.PartsDone {
		d.Parts += len(ps)
	}
	if d.Skills, err = s.d.Store.ListSkills(ctx, u.ID); err != nil {
		s.fail(w, r, err)
		return
	}
	// Show the level the learning rules compute (it can drop after a failed recheck).
	for i := range d.Skills {
		d.Skills[i].Level = learn.EffectiveLevel(d.Skills[i])
	}
	sort.SliceStable(d.Skills, func(i, j int) bool {
		if d.Skills[i].Level != d.Skills[j].Level {
			return d.Skills[i].Level > d.Skills[j].Level
		}
		return d.Skills[i].SkillID < d.Skills[j].SkillID
	})
	qs, err := s.d.Store.ListQuizAttempts(ctx, u.ID, "", 6)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, q := range qs {
		d.Results = append(d.Results, resultRow{At: q.CreatedAt, Lesson: s.lesson(r, q.LessonID), LessonID: q.LessonID, Kind: "quiz",
			Summary: itoa(q.Correct) + " of " + itoa(q.Total) + " right", Passed: int(q.Score*100+0.5) >= learn.PassExplain})
	}
	labs, err := s.d.Store.ListLabResults(ctx, u.ID, "", 6)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	for _, l := range labs {
		d.Results = append(d.Results, resultRow{At: l.CreatedAt, Lesson: s.lesson(r, l.LessonID), LessonID: l.LessonID, Kind: "lab",
			Summary: itoa(l.StepsPassed) + " of " + itoa(l.StepsTotal) + " steps", Passed: l.Passed})
	}
	sort.SliceStable(d.Results, func(i, j int) bool { return d.Results[i].At.After(d.Results[j].At) })
	if len(d.Results) > 8 {
		d.Results = d.Results[:8]
	}
	if d.Jobs, err = s.d.Store.ListJobs(ctx, u.ID, 5); err != nil {
		s.fail(w, r, err)
		return
	}
	s.render(w, r, http.StatusOK, "me", s.newView(r, "My progress", d))
}

// ---- connect an AI tutor and the command line tool ----

type download struct{ System, File string }

type connectData struct {
	MCP       string
	Base      string
	Token     string // shown once
	Connected bool
	Online    bool
	Downloads []download
	Setup     setup
	CSRF      string
}

var downloadNames = []download{
	{"Windows", "fromscratch-windows-amd64.exe"},
	{"Windows on ARM", "fromscratch-windows-arm64.exe"},
	{"Mac with Apple chip", "fromscratch-darwin-arm64"},
	{"Mac with Intel chip", "fromscratch-darwin-amd64"},
	{"Linux", "fromscratch-linux-amd64"},
	{"Linux on ARM", "fromscratch-linux-arm64"},
}

func (s *Server) connectData(r *http.Request, v *view) (*connectData, error) {
	u := auth.UserFrom(r.Context())
	d := &connectData{MCP: s.d.BaseURL + "/mcp", Base: s.d.BaseURL, CSRF: v.CSRF, Online: s.d.Jobs.AgentOnline(u.ID),
		Setup: newSetup(s.d.BaseURL, r.UserAgent())}
	for _, x := range downloadNames {
		if s.d.DownloadDir == "" {
			break
		}
		if st, err := os.Stat(filepath.Join(s.d.DownloadDir, x.File)); err == nil && st.Mode().IsRegular() {
			d.Downloads = append(d.Downloads, x)
		}
	}
	var err error
	d.Connected, err = s.connected(r, u.ID)
	return d, err
}

func (s *Server) connectPage(w http.ResponseWriter, r *http.Request) {
	v := s.newView(r, "Connect your AI", nil)
	d, err := s.connectData(r, v)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	v.D = d
	s.render(w, r, http.StatusOK, "connect", v)
}

func (s *Server) connectToken(w http.ResponseWriter, r *http.Request) {
	// A key must not be able to make another key: ending it would then not end the access.
	if auth.IsBearer(r) {
		s.forbidden(w, r, "Sign in with your browser to make an access key.")
		return
	}
	v := s.newView(r, "Connect your AI", nil)
	raw, _, err := s.d.Auth.CreateAPIToken(r.Context(), auth.UserFrom(r.Context()), "Claude Code")
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d, err := s.connectData(r, v)
	if err != nil {
		s.fail(w, r, err)
		return
	}
	d.Token = raw
	v.D = d
	s.render(w, r, http.StatusOK, "connect", v)
}

var reDownload = regexp.MustCompile(`^(fromscratch-[a-z0-9]+-[a-z0-9]+(\.exe)?|SHA256SUMS)$`)

// download serves the command line tool built with this release.
func (s *Server) download(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("file")
	known := name == "SHA256SUMS" || slices.ContainsFunc(downloadNames, func(d download) bool { return d.File == name })
	if s.d.DownloadDir == "" || !known || !reDownload.MatchString(name) {
		s.notFound(w, r)
		return
	}
	p := filepath.Join(s.d.DownloadDir, name)
	if st, err := os.Stat(p); err != nil || !st.Mode().IsRegular() {
		s.notFound(w, r)
		return
	}
	if name != "SHA256SUMS" {
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Content-Disposition", `attachment; filename="`+name+`"`)
	}
	w.Header().Set("Cache-Control", "public, max-age=300")
	http.ServeFile(w, r, p)
}

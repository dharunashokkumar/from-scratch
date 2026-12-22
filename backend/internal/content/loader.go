package content

import (
	"bytes"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"

	"gopkg.in/yaml.v3"
)

var (
	reLessonDir = regexp.MustCompile(`^(\d+)-([a-z0-9][a-z0-9-]*)$`)
	reDiagram   = regexp.MustCompile(`^diagram(-[a-z0-9][a-z0-9-]*)?\.(d2|mmd)$`)
)

// Load loads, validates and renders the library under root (the content/
// dir that contains tracks/). Lessons and tracks with errors are skipped but
// the Library is still returned. err is only for I/O problems on root.
func Load(root string, opts Options) (*Library, []Problem, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, nil, err
	}
	st, err := os.Stat(abs)
	if err != nil {
		return nil, nil, err
	}
	if !st.IsDir() {
		return nil, nil, fmt.Errorf("content root %s is not a directory", abs)
	}
	tracksDir := filepath.Join(abs, "tracks")
	entries, err := os.ReadDir(tracksDir)
	if err != nil {
		return nil, nil, fmt.Errorf("read tracks dir: %w", err)
	}

	lib := &Library{Root: abs, Lessons: map[string]*Lesson{}}
	var probs []Problem
	firstSeen := map[string]string{} // lesson id -> rel path of lesson.md
	var all []*Lesson

	for _, e := range entries {
		if !e.IsDir() || skipName(e.Name()) {
			continue
		}
		tdir := filepath.Join(tracksDir, e.Name())
		t, ps := loadTrack(abs, tdir)
		probs = append(probs, ps...)
		if t == nil {
			continue
		}
		lessonsByID := map[string]*Lesson{}
		var folderOrder []*Lesson
		skipped := map[string]bool{}
		lentries, err := os.ReadDir(tdir)
		if err != nil {
			probs = append(probs, Problem{relPath(abs, tdir), SevError, "cannot read track dir: " + err.Error()})
			continue
		}
		for _, le := range lentries {
			if !le.IsDir() || skipName(le.Name()) {
				continue
			}
			ldir := filepath.Join(tdir, le.Name())
			m := reLessonDir.FindStringSubmatch(le.Name())
			if m == nil {
				probs = append(probs, Problem{relPath(abs, ldir), SevWarning, "folder name is not NN-lesson-id; ignored"})
				continue
			}
			l, ps := loadLesson(abs, t, ldir, m[2])
			probs = append(probs, ps...)
			if l == nil {
				skipped[m[2]] = true
				continue
			}
			lpath := relPath(abs, filepath.Join(ldir, "lesson.md"))
			if prev, dup := firstSeen[l.ID]; dup {
				probs = append(probs, Problem{lpath, SevError, fmt.Sprintf("duplicate lesson id %q (first defined in %s)", l.ID, prev)})
				skipped[l.ID] = true
				continue
			}
			firstSeen[l.ID] = lpath
			lessonsByID[l.ID] = l
			folderOrder = append(folderOrder, l)
		}

		// Track.Lessons follows Track.Order; the rest are appended.
		used := map[string]bool{}
		tpath := relPath(abs, filepath.Join(tdir, "track.yaml"))
		for _, id := range t.Order {
			if used[id] {
				probs = append(probs, Problem{tpath, SevWarning, fmt.Sprintf("order lists %q twice", id)})
				continue
			}
			l := lessonsByID[id]
			if l == nil {
				if !skipped[id] {
					probs = append(probs, Problem{tpath, SevWarning, fmt.Sprintf("order lists unknown lesson %q", id)})
				}
				continue
			}
			used[id] = true
			t.Lessons = append(t.Lessons, l)
		}
		for _, l := range folderOrder {
			if !used[l.ID] {
				probs = append(probs, Problem{tpath, SevWarning, fmt.Sprintf("lesson %q is not in order; appended", l.ID)})
				t.Lessons = append(t.Lessons, l)
			}
		}
		for _, l := range t.Lessons {
			lib.Lessons[l.ID] = l
			all = append(all, l)
		}
		lib.Tracks = append(lib.Tracks, t)
	}
	sort.Slice(lib.Tracks, func(i, j int) bool { return lib.Tracks[i].ID < lib.Tracks[j].ID })

	probs = append(probs, crossChecks(lib)...)
	probs = append(probs, loadPaths(lib)...)

	probs = append(probs, renderDiagrams(newD2Renderer(opts), abs, all)...)
	for _, l := range all {
		renderLesson(l)
	}
	sortProblems(probs)
	return lib, probs, nil
}

// Validate loads root and returns every problem found (I/O errors on root
// become a single error problem).
func Validate(root string) []Problem {
	_, ps, err := Load(root, Options{})
	if err != nil {
		return append(ps, Problem{Path: ".", Severity: SevError, Msg: err.Error()})
	}
	return ps
}

// Track returns the track with the given id, or nil.
func (l *Library) Track(id string) *Track {
	if l == nil {
		return nil
	}
	for _, t := range l.Tracks {
		if t.ID == id {
			return t
		}
	}
	return nil
}

// Lesson returns the lesson with the given id, or nil.
func (l *Library) Lesson(id string) *Lesson {
	if l == nil {
		return nil
	}
	return l.Lessons[id]
}

// AllLessons returns every lesson, tracks in ID order and lessons in track order.
func (l *Library) AllLessons() []*Lesson {
	if l == nil {
		return nil
	}
	var out []*Lesson
	for _, t := range l.Tracks {
		out = append(out, t.Lessons...)
	}
	return out
}

func skipName(n string) bool { return strings.HasPrefix(n, ".") || strings.HasPrefix(n, "_") }

func relPath(root, p string) string {
	r, err := filepath.Rel(root, p)
	if err != nil {
		return filepath.ToSlash(p)
	}
	return filepath.ToSlash(r)
}

// decodeYAML decodes strictly; unknown fields become a warning and the
// lenient decode is used.
func decodeYAML(data []byte, v any, path string) []Problem {
	dec := yaml.NewDecoder(bytes.NewReader(data))
	dec.KnownFields(true)
	err := dec.Decode(v)
	if err == nil || errors.Is(err, io.EOF) {
		return nil
	}
	if lerr := yaml.Unmarshal(data, v); lerr != nil {
		return []Problem{{path, SevError, "invalid YAML: " + oneLine(lerr.Error())}}
	}
	return []Problem{{path, SevWarning, "YAML: " + oneLine(err.Error())}}
}

func loadTrack(root, dir string) (*Track, []Problem) {
	path := filepath.Join(dir, "track.yaml")
	rp := relPath(root, path)
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, []Problem{{rp, SevError, "missing track.yaml"}}
	}
	t := &Track{}
	ps := decodeYAML(data, t, rp)
	if hasError(ps) {
		return nil, ps
	}
	t.Dir = dir
	ps = append(ps, validateTrack(rp, filepath.Base(dir), t)...)
	if hasError(ps) {
		return nil, ps
	}
	return t, ps
}

// splitFrontmatter returns the YAML frontmatter, the body and the 1-based
// line where the body starts.
func splitFrontmatter(src string) (fm, body string, ok bool) {
	src = strings.TrimPrefix(src, "\ufeff")
	src = strings.ReplaceAll(src, "\r\n", "\n")
	if !strings.HasPrefix(src, "---\n") {
		return "", src, false
	}
	rest := src[4:]
	if strings.HasPrefix(rest, "---\n") || rest == "---" {
		return "", strings.TrimPrefix(rest, "---\n"), true
	}
	i := strings.Index(rest, "\n---\n")
	if i < 0 {
		if strings.HasSuffix(rest, "\n---") {
			return rest[:len(rest)-4], "", true
		}
		return "", src, false
	}
	return rest[:i+1], rest[i+5:], true
}

func loadLesson(root string, t *Track, dir, folderID string) (*Lesson, []Problem) {
	var ps []Problem
	lpath := filepath.Join(dir, "lesson.md")
	lrp := relPath(root, lpath)
	data, err := os.ReadFile(lpath)
	if err != nil {
		return nil, []Problem{{lrp, SevError, "missing lesson.md"}}
	}
	fm, body, ok := splitFrontmatter(string(data))
	if !ok {
		return nil, []Problem{{lrp, SevError, "missing YAML frontmatter (--- ... ---)"}}
	}
	l := &Lesson{Dir: dir, Body: body, source: sectionSources(body)}
	ps = append(ps, decodeYAML([]byte(fm), l, lrp)...)
	if hasError(ps) {
		return nil, ps
	}
	var raw map[string]any
	_ = yaml.Unmarshal([]byte(fm), &raw)
	ps = append(ps, validateFrontmatter(lrp, raw, l, t.ID, folderID)...)

	// Diagrams.
	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if e.IsDir() || !reDiagram.MatchString(e.Name()) {
			continue
		}
		src, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			ps = append(ps, Problem{relPath(root, filepath.Join(dir, e.Name())), SevError, err.Error()})
			continue
		}
		name := strings.TrimSuffix(strings.TrimSuffix(e.Name(), ".d2"), ".mmd")
		l.Diagrams = append(l.Diagrams, Diagram{Name: name, File: e.Name(), Source: string(src)})
		if strings.TrimSpace(string(src)) == "" {
			ps = append(ps, Problem{relPath(root, filepath.Join(dir, e.Name())), SevError, "diagram file is empty"})
		}
	}
	sort.SliceStable(l.Diagrams, func(i, j int) bool {
		a, b := l.Diagrams[i].Name, l.Diagrams[j].Name
		if (a == "diagram") != (b == "diagram") {
			return a == "diagram"
		}
		return l.Diagrams[i].File < l.Diagrams[j].File
	})
	if len(l.Diagrams) == 0 {
		ps = append(ps, Problem{relPath(root, dir), SevError, "no diagram.d2 (or diagram-*.d2 / *.mmd) file"})
	}

	ps = append(ps, validateBody(lrp, body, l.Diagrams)...)

	// lab.yaml
	if data, err := os.ReadFile(filepath.Join(dir, "lab.yaml")); err == nil {
		rp := relPath(root, filepath.Join(dir, "lab.yaml"))
		lab := &Lab{}
		lps := decodeYAML(data, lab, rp)
		if !hasError(lps) {
			lps = append(lps, validateLab(rp, dir, lab)...)
			lps = append(lps, preparePractice(rp, lab)...)
			if lab.Starter != "" && filepath.IsLocal(lab.Starter) {
				if b, err := os.ReadFile(filepath.Join(dir, lab.Starter)); err == nil {
					lab.StarterSource = string(b)
				}
			}
			l.Lab = lab
		}
		ps = append(ps, lps...)
	} else {
		ps = append(ps, Problem{relPath(root, dir), SevWarning, "no lab.yaml"})
	}

	// quiz.yaml
	if data, err := os.ReadFile(filepath.Join(dir, "quiz.yaml")); err == nil {
		rp := relPath(root, filepath.Join(dir, "quiz.yaml"))
		q := &Quiz{}
		qps := decodeYAML(data, q, rp)
		if !hasError(qps) {
			qps = append(qps, validateQuiz(rp, q)...)
			l.Quiz = q
		}
		ps = append(ps, qps...)
	} else {
		ps = append(ps, Problem{relPath(root, dir), SevWarning, "no quiz.yaml"})
	}

	xs, xps := loadPracticeFile(root, dir, l)
	l.practice = xs
	ps = append(ps, xps...)

	// interview.md
	if data, err := os.ReadFile(filepath.Join(dir, "interview.md")); err == nil {
		rp := relPath(root, filepath.Join(dir, "interview.md"))
		blocks := parseInterviewBlocks(string(data))
		ps = append(ps, validateInterview(rp, blocks)...)
		for _, b := range blocks {
			l.Interview = append(l.Interview, b.Q)
		}
	} else {
		ps = append(ps, Problem{relPath(root, dir), SevWarning, "no interview.md"})
	}

	if hasError(ps) {
		return nil, ps
	}
	return l, ps
}

func fileExists(p string) bool {
	st, err := os.Stat(p)
	return err == nil && !st.IsDir()
}

// oneLine collapses a multi-line message onto one line.
func oneLine(s string) string {
	return strings.Join(strings.Fields(strings.ReplaceAll(s, "\n", " ; ")), " ")
}

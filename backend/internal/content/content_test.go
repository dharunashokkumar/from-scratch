package content

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

const fixture = "testdata"

var noD2 = Options{D2Path: "/nonexistent/d2"}

func loadFixture(t *testing.T, opts Options) *Library {
	t.Helper()
	lib, ps, err := Load(fixture, opts)
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := CountProblems(ps); e != 0 {
		t.Fatalf("fixture has errors: %+v", ps)
	}
	return lib
}

func TestLoadFixture(t *testing.T) {
	lib := loadFixture(t, noD2)
	if len(lib.Tracks) != 2 || len(lib.Lessons) != 3 {
		t.Fatalf("got %d tracks %d lessons", len(lib.Tracks), len(lib.Lessons))
	}
	if lib.Tracks[0].ID != "dsa" || lib.Tracks[1].ID != "linux" {
		t.Fatalf("tracks not sorted: %s %s", lib.Tracks[0].ID, lib.Tracks[1].ID)
	}
	lx := lib.Track("linux")
	if len(lx.Lessons) != 2 || lx.Lessons[0].ID != "linux-files" || lx.Lessons[1].ID != "linux-permissions" {
		t.Fatalf("linux order wrong")
	}
	l := lib.Lesson("linux-files")
	for _, k := range SectionKeys {
		if strings.TrimSpace(string(l.Sections[k])) == "" {
			t.Errorf("section %s empty", k)
		}
	}
	if !strings.Contains(string(l.Sections["learn"]), "<strong>path</strong>") {
		t.Errorf("learn: %s", l.Sections["learn"])
	}
	if strings.Contains(string(l.Sections["learn"]), "Why it matters") {
		t.Errorf("section leaked heading")
	}
	if !strings.Contains(string(l.HTML), "<h2") {
		t.Errorf("whole HTML lacks headings")
	}
	if l.Quiz == nil || len(l.Quiz.Questions) != 3 || l.Lab == nil || len(l.Interview) != 1 {
		t.Fatalf("lesson parts missing")
	}
	if _, ok := l.Quiz.Questions[0].Answer.(int); !ok {
		t.Errorf("mcq answer not normalised: %T", l.Quiz.Questions[0].Answer)
	}
	if _, ok := l.Quiz.Questions[1].Answer.([]string); !ok {
		t.Errorf("short answer not normalised: %T", l.Quiz.Questions[1].Answer)
	}
	if _, ok := l.Quiz.Questions[2].Answer.([]int); !ok {
		t.Errorf("order answer not normalised: %T", l.Quiz.Questions[2].Answer)
	}
	ds := lib.Lesson("dsa-two-sum")
	if !strings.Contains(ds.Lab.StarterSource, "unordered_map") {
		t.Errorf("starter source not loaded")
	}
	if len(ds.Diagrams) != 1 || ds.Diagrams[0].Name != "diagram" || ds.Diagrams[0].File != "diagram.d2" {
		t.Errorf("diagrams: %+v", ds.Diagrams)
	}
	if !filepath.IsAbs(lib.Root) {
		t.Errorf("root not absolute")
	}
}

func TestFallbackRenderingWithoutD2(t *testing.T) {
	lib := loadFixture(t, noD2)
	pic := string(lib.Lesson("linux-files").Sections["picture"])
	want := `<figure class="diagram diagram-source"><pre><code class="language-d2">root: &#34;/&#34;`
	if !strings.Contains(pic, want) || !strings.Contains(pic, "install d2 to render") {
		t.Fatalf("fallback missing: %s", pic)
	}
	if strings.Contains(pic, "<p><figure") || strings.Contains(pic, "<img") {
		t.Errorf("diagram should replace the paragraph: %s", pic)
	}
}

func TestD2Rendering(t *testing.T) {
	bin, err := exec.LookPath("d2")
	if err != nil {
		gp := filepath.Join(os.Getenv("HOME"), "go", "bin", "d2")
		if _, e := os.Stat(gp); e != nil {
			t.Skip("d2 not installed")
		}
		bin = gp
	}
	cache := t.TempDir()
	lib := loadFixture(t, Options{D2Path: bin, CacheDir: cache})
	d := lib.Lesson("linux-files").Diagrams[0]
	if !strings.HasPrefix(string(d.SVG), "<svg") {
		t.Fatalf("no svg: %.100s", d.SVG)
	}
	pic := string(lib.Lesson("linux-files").Sections["picture"])
	if !strings.Contains(pic, `<figure class="diagram"><svg`) {
		t.Fatalf("svg not embedded: %.200s", pic)
	}
	if ents, _ := os.ReadDir(cache); len(ents) == 0 {
		t.Errorf("disk cache empty")
	}
}

func TestSanitizeSVG(t *testing.T) {
	in := `<?xml version="1.0"?><svg onload="x()"><script>alert(1)</script><a href="javascript:x()">a</a><SCRIPT src=x />ok</svg>`
	out := sanitizeSVG(in)
	for _, bad := range []string{"<?xml", "script", "SCRIPT", "onload", "javascript:"} {
		if strings.Contains(out, bad) {
			t.Errorf("%q survived: %s", bad, out)
		}
	}
	if !strings.HasPrefix(out, "<svg") || !strings.Contains(out, "ok") {
		t.Errorf("bad output: %s", out)
	}
}

func TestMermaidFallback(t *testing.T) {
	l := &Lesson{Body: "## Picture\n![d](diagram-flow.mmd)\n", Diagrams: []Diagram{{Name: "diagram-flow", File: "diagram-flow.mmd", Source: "graph TD; A-->B"}}}
	renderLesson(l)
	if !strings.Contains(string(l.Sections["picture"]), `<pre class="mermaid">graph TD; A--&gt;B</pre>`) {
		t.Fatalf("got %s", l.Sections["picture"])
	}
}

func TestRawHTMLDisabled(t *testing.T) {
	h := string(RenderMarkdown("hi <script>alert(1)</script>\n\n| a | b |\n|---|---|\n| 1 | 2 |\n"))
	if strings.Contains(h, "<script>") {
		t.Fatalf("raw html rendered: %s", h)
	}
	if !strings.Contains(h, "<table>") {
		t.Errorf("GFM table missing: %s", h)
	}
}

func TestSplitSections(t *testing.T) {
	body := "intro text\n## Why it matters\nw\n```\n## Not a heading\n```\n## Learn\nl\n## Extra\nx\n"
	ss := splitSections(body)
	if len(ss) != 4 {
		t.Fatalf("got %d sections: %+v", len(ss), ss)
	}
	if ss[0].Key != "intro" || ss[1].Key != "why" || ss[2].Key != "learn" || ss[3].Key != "" || ss[3].Heading != "Extra" {
		t.Fatalf("keys: %+v", ss)
	}
	if !strings.Contains(ss[1].Body, "## Not a heading") {
		t.Errorf("fenced heading split")
	}
	l := &Lesson{Body: body}
	renderLesson(l)
	if !strings.Contains(string(l.Sections["learn"]), "Extra") {
		t.Errorf("unknown section not folded into previous: %s", l.Sections["learn"])
	}
	if _, ok := l.Sections["intro"]; !ok {
		t.Errorf("intro missing")
	}
}

func TestParseInterview(t *testing.T) {
	src := "# Interview\n\n### Q: What is a pipe?\n**Mode:** ai-pair\n\nA pipe sends **stdout** to stdin.\n\n```sh\nls | wc -l\n```\n\n**Follow-ups:**\n- What is `|&`?\n* Named pipes?\n1. Buffer size?\n\n### Q: Second\n**Mode:** no-ai\nShort answer.\n"
	qs := ParseInterview(src)
	if len(qs) != 2 {
		t.Fatalf("got %d", len(qs))
	}
	q := qs[0]
	if q.Question != "What is a pipe?" || q.Mode != "ai-pair" {
		t.Fatalf("%+v", q)
	}
	if !strings.Contains(string(q.Answer), "<strong>stdout</strong>") || !strings.Contains(string(q.Answer), "ls | wc -l") {
		t.Errorf("answer: %s", q.Answer)
	}
	if strings.Contains(string(q.Answer), "Mode") || strings.Contains(string(q.Answer), "Follow") {
		t.Errorf("answer leaked: %s", q.Answer)
	}
	if len(q.FollowUps) != 3 || q.FollowUps[0] != "What is `|&`?" {
		t.Errorf("follow-ups: %q", q.FollowUps)
	}
	if qs[1].Mode != "no-ai" || !strings.Contains(string(qs[1].Answer), "Short answer.") || len(qs[1].FollowUps) != 0 {
		t.Errorf("second: %+v", qs[1])
	}
}

func TestScoreQuiz(t *testing.T) {
	q := &Quiz{Questions: []Question{
		{Type: "mcq", Options: []string{"a", "b", "c"}, Answer: 2, Explain: "e"},
		{Type: "short", Answer: []any{"Hard  Link", "hardlink"}},
		{Type: "short", Answer: "/"},
		{Type: "order", Options: []string{"x", "y", "z"}, Answer: []any{1, 2, 0}},
	}}
	r := ScoreQuiz(q, []string{"2", "  hard link ", "/", "1, 2,0"})
	if r.Correct != 4 || r.Total != 4 || r.Score != 1 {
		t.Fatalf("all right: %+v", r)
	}
	if r.PerQ[0].Want != "c" || r.PerQ[0].Explain != "e" || r.PerQ[3].Want != "y -> z -> x" || r.PerQ[1].Want != "Hard  Link" {
		t.Errorf("want: %+v", r.PerQ)
	}
	r = ScoreQuiz(q, []string{"1", "soft link", ""})
	if r.Correct != 0 || r.Score != 0 || len(r.PerQ) != 4 {
		t.Fatalf("all wrong: %+v", r)
	}
	r = ScoreQuiz(q, []string{"x", "HARDLINK", "/", "1,2"})
	if r.Correct != 2 || r.Score != 0.5 {
		t.Fatalf("half: %+v", r)
	}
	if ScoreQuiz(nil, nil).Total != 0 {
		t.Error("nil quiz")
	}
}

func TestScoreFixtureQuiz(t *testing.T) {
	lib := loadFixture(t, noD2)
	r := ScoreQuiz(lib.Lesson("linux-files").Quiz, []string{"1", " / ", "1,2,0"})
	if r.Correct != 3 {
		t.Fatalf("%+v", r)
	}
	if r.PerQ[2].Want != "/ -> /home -> /home/you" {
		t.Errorf("want %q", r.PerQ[2].Want)
	}
}

func TestValidateBroken(t *testing.T) {
	root := filepath.Join(fixture, "broken")
	lib, ps, err := Load(root, noD2)
	if err != nil {
		t.Fatal(err)
	}
	has := func(path, sev, sub string) {
		t.Helper()
		for _, p := range ps {
			if strings.HasPrefix(p.Path, path) && p.Severity == sev && strings.Contains(p.Msg, sub) {
				return
			}
		}
		t.Errorf("missing %s %s %q", path, sev, sub)
	}
	b := "tracks/bad/"
	has(b+"01-no-frontmatter/lesson.md", SevError, "frontmatter")
	has(b+"02-bad-fields/lesson.md", SevError, "not kebab-case")
	has(b+"02-bad-fields/lesson.md", SevError, "does not match folder track")
	has(b+"02-bad-fields/lesson.md", SevError, "level 7")
	has(b+"02-bad-fields/lesson.md", SevError, `skill "Not Kebab"`)
	has(b+"02-bad-fields/lesson.md", SevError, `interview mode "human"`)
	has(b+"03-missing-section", SevError, "no diagram")
	has(b+"03-missing-section/lesson.md", SevError, `missing section "## Learn"`)
	has(b+"03-missing-section/lesson.md", SevWarning, "out of contract order")
	has(b+"03-missing-section/lesson.md", SevError, "## Picture must embed")
	has(b+"03-missing-section/lesson.md", SevError, `missing diagram file "diagram-gone.d2"`)
	has(b+"04-bad-lab/lab.yaml", SevError, `kind "python"`)
	has(b+"05-cpp-lab/lab.yaml", SevError, "needs starter")
	has(b+"05-cpp-lab/lab.yaml", SevError, "needs tests")
	has(b+"06-breakfix-lab/lab.yaml", SevError, "needs goal")
	has(b+"07-bad-quiz/quiz.yaml", SevError, "out of range")
	has(b+"07-bad-quiz/quiz.yaml", SevError, "not a permutation")
	has(b+"07-bad-quiz/quiz.yaml", SevError, `unknown question type "essay"`)
	has(b+"08-bad-interview/interview.md", SevError, `mode "whatever"`)
	has(b+"08-bad-interview/interview.md", SevError, "missing model answer")
	has(b+"10-unknown-prereq/lesson.md", SevWarning, `unknown prerequisite "nope"`)
	has("tracks/bad/track.yaml", SevWarning, `"not-in-order" is not in order`)
	has("tracks/bad/track.yaml", SevWarning, `unknown lesson "ghost-lesson"`)
	has("tracks/bad/notalesson", SevWarning, "NN-lesson-id")
	has("tracks/bad2/01-dup-lesson/lesson.md", SevError, "duplicate lesson id")
	has("tracks/mismatch/track.yaml", SevError, "must match folder name")

	// Only the valid lessons survive.
	var ids []string
	for _, l := range lib.AllLessons() {
		ids = append(ids, l.ID)
	}
	if strings.Join(ids, ",") != "dup-lesson,unknown-prereq,not-in-order" {
		t.Errorf("loaded lessons: %v", ids)
	}
	if lib.Track("mismatch") != nil || lib.Track("bad2") == nil {
		t.Errorf("track skipping wrong")
	}
	for _, p := range ps {
		if strings.HasPrefix(p.Path, "/") {
			t.Errorf("absolute path in problem: %s", p.Path)
		}
	}
}

func TestValidateAndRunValidate(t *testing.T) {
	if e, _ := CountProblems(Validate(fixture)); e != 0 {
		t.Errorf("fixture errors")
	}
	var buf bytes.Buffer
	if code := RunValidate(fixture, Options{D2Path: "/nonexistent/d2"}, &buf); code != 0 {
		t.Fatalf("exit %d: %s", code, buf.String())
	}
	if !strings.Contains(buf.String(), "2 tracks, 3 lessons, 0 errors, 4 warnings") {
		t.Errorf("summary: %s", buf.String())
	}
	buf.Reset()
	if code := RunValidate(filepath.Join(fixture, "broken"), Options{D2Path: "/nonexistent/d2"}, &buf); code != 1 {
		t.Fatalf("broken exit %d", code)
	}
	if !strings.Contains(buf.String(), "tracks/bad/04-bad-lab/lab.yaml: error: ") {
		t.Errorf("line format: %s", buf.String())
	}
	buf.Reset()
	if code := RunValidate(filepath.Join(t.TempDir(), "nope"), Options{}, &buf); code != 1 {
		t.Errorf("missing root should exit 1")
	}
}

func copyTree(t *testing.T, src, dst string) {
	t.Helper()
	err := filepath.Walk(src, func(p string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(src, p)
		if info.IsDir() {
			if rel == "broken" {
				return filepath.SkipDir
			}
			return os.MkdirAll(filepath.Join(dst, rel), 0o755)
		}
		b, err := os.ReadFile(p)
		if err != nil {
			return err
		}
		return os.WriteFile(filepath.Join(dst, rel), b, 0o644)
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestHolderReloadAndWatch(t *testing.T) {
	dir := t.TempDir()
	copyTree(t, fixture, dir)
	h, ps, err := NewHolder(dir, noD2)
	if err != nil {
		t.Fatal(err)
	}
	if e, _ := CountProblems(ps); e != 0 || len(h.Get().Lessons) != 3 {
		t.Fatalf("initial load: %+v", ps)
	}
	old := h.Get()
	lp := filepath.Join(dir, "tracks/linux/01-linux-files/lesson.md")
	b, _ := os.ReadFile(lp)
	if err := os.WriteFile(lp, bytes.Replace(b, []byte("title: Files and directories"), []byte("title: Files and folders"), 1), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, err := h.Reload(); err != nil {
		t.Fatal(err)
	}
	if h.Get().Lesson("linux-files").Title != "Files and folders" || old.Lesson("linux-files").Title != "Files and directories" {
		t.Fatalf("reload did not swap")
	}

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	done := make(chan struct{})
	go func() { h.Watch(ctx, 20*time.Millisecond, nil); close(done) }()
	time.Sleep(50 * time.Millisecond)
	b, _ = os.ReadFile(lp)
	_ = os.WriteFile(lp, bytes.Replace(b, []byte("title: Files and folders"), []byte("title: Watched"), 1), 0o644)
	future := time.Now().Add(2 * time.Second)
	_ = os.Chtimes(lp, future, future)
	deadline := time.Now().Add(3 * time.Second)
	for h.Get().Lesson("linux-files").Title != "Watched" {
		if time.Now().After(deadline) {
			t.Fatal("watch did not reload")
		}
		time.Sleep(10 * time.Millisecond)
	}
	cancel()
	<-done

	// Broken root on reload keeps the old library.
	_ = os.RemoveAll(filepath.Join(dir, "tracks"))
	if _, err := h.Reload(); err == nil {
		t.Error("expected error for missing tracks dir")
	}
	if h.Get().Lesson("linux-files") == nil {
		t.Error("old library lost")
	}
}

func TestShortAcceptField(t *testing.T) {
	q := &Quiz{Questions: []Question{{Type: "short", Q: "q", Answer: "28", Accept: []string{"exit 28"}}}}
	if ps := validateQuiz("quiz.yaml", q); hasError(ps) {
		t.Fatal(ps)
	}
	if got := q.Questions[0].Answer.([]string); len(got) != 2 {
		t.Fatalf("accept not merged: %v", got)
	}
	if r := ScoreQuiz(q, []string{"Exit  28"}); r.Correct != 1 || r.PerQ[0].Want != "28" {
		t.Fatalf("%+v", r)
	}
}

func TestSelfScoredStepValid(t *testing.T) {
	lab := &Lab{ID: "x-lab", Kind: "terminal", Env: "docker:ubuntu-24.04", Steps: []LabStep{{Prompt: "score it", Rubric: []string{"a"}}}}
	for _, p := range validateLab("x", t.TempDir(), lab) {
		if p.Severity == SevError {
			t.Fatalf("a step with a rubric and no check is self-scored, not an error: %s", p.Msg)
		}
	}
}

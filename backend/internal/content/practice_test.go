package content

import (
	"strings"
	"testing"
)

func TestPracticeFixtureDetected(t *testing.T) {
	lib, ps, err := Load("testdata/practice", Options{NoD2: true})
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range ps {
		if p.Severity == SevError || strings.Contains(p.Msg, "practice") || strings.Contains(p.Msg, "section") || strings.Contains(p.Msg, "marking") {
			t.Errorf("problem: %+v", p)
		}
	}
	lab := lib.Lessons["apt-practice"].Lab
	if !lab.Practice || lab.PracticeSalt != "fs-apt:apt-practice-lab" {
		t.Fatalf("not detected: %+v", lab)
	}
	for i, st := range lab.Steps {
		if len(st.Answers16) != 1 || len(st.Answers16[0]) != 16 {
			t.Errorf("step %d: %v", i+1, st.Answers16)
		}
	}
	if len(lab.Sections) != 2 || lab.Sections[0].Name != "Section A: Quant" || lab.Sections[0].Minutes != 2 ||
		lab.Sections[1].Steps[0] != 3 || lab.Sections[1].Steps[1] != 4 {
		t.Fatalf("derived sections %+v", lab.Sections)
	}
	if sc := lab.Scoring(); sc.Correct != 1 || sc.Wrong != -0.25 || sc.Blank != 0 {
		t.Fatalf("scoring %+v", sc)
	}
	if !strings.HasPrefix(lab.PracticeIntro, "A made-up practice set") || strings.Contains(lab.PracticeIntro, "answer <") {
		t.Fatalf("intro %q", lab.PracticeIntro)
	}

	// ordinary labs stay ordinary
	lib2, _, _ := Load(fixture, Options{NoD2: true})
	if l := lib2.Lessons["linux-files"].Lab; l.Practice || l.Steps[0].Answers16 != nil {
		t.Fatal("linux lab must not be a practice set")
	}
}

func practiceLab() *Lab {
	lib, _, _ := Load("testdata/practice", Options{NoD2: true})
	l := *lib.Lessons["apt-practice"].Lab
	l.Steps = append([]LabStep(nil), l.Steps...)
	l.Sections = nil
	return &l
}

func TestPracticeChecks(t *testing.T) {
	if n, hs, ok := ParsePracticeCheck(` case "$(lab-hash 12)" in 0123456789abcdef|fedcba9876543210) exit 0;; *) exit 1;; esac `); !ok || n != 12 || len(hs) != 2 {
		t.Fatalf("case form: %v %v %v", n, hs, ok)
	}
	for _, bad := range []string{`test "$(lab-hash 1)" = 0123`, `test "$(lab-hash 1)" = 0123456789ABCDEF`, `test -f /lab/answers/q01`, `test "$(lab-hash 1)" = 0123456789abcdef && true`} {
		if _, _, ok := ParsePracticeCheck(bad); ok {
			t.Errorf("accepted %q", bad)
		}
	}

	// a step whose check reads another question's hash: not a practice set
	l := practiceLab()
	l.Steps[1].Check = `test "$(lab-hash 3)" = 0123456789abcdef`
	ps := preparePractice("x", l)
	if l.Practice || len(ps) == 0 {
		t.Fatalf("wrong N accepted: %+v", ps)
	}

	// a different normalisation script: not a practice set
	l = practiceLab()
	l.Setup = strings.Replace(l.Setup, `-e 's/%$//' `, "", 1)
	ps = preparePractice("x", l)
	if l.Practice || !strings.Contains(ps[0].Msg, "differs") {
		t.Fatalf("script change accepted: %+v", ps)
	}
}

func TestPracticeSectionsAndMarkingValidation(t *testing.T) {
	l := practiceLab()
	l.Sections = []LabSection{{Name: "One", Steps: []int{1, 3}, Minutes: 2}, {Name: "Two", Steps: []int{4, 4}, Minutes: 1}}
	if ps := preparePractice("x", l); len(ps) != 0 || len(l.Sections) != 2 || l.Sections[0].Name != "One" {
		t.Fatalf("explicit sections: %+v %+v", ps, l.Sections)
	}

	for _, bad := range [][]LabSection{
		{{Name: "One", Steps: []int{1, 2}, Minutes: 2}},                                                // gap
		{{Name: "One", Steps: []int{2, 4}, Minutes: 2}},                                                // does not start at 1
		{{Name: "", Steps: []int{1, 4}, Minutes: 2}},                                                   // no name
		{{Name: "One", Steps: []int{1, 4}, Minutes: 0}},                                                // no minutes
		{{Name: "One", Steps: []int{1}, Minutes: 2}},                                                   // not [from, to]
		{{Name: "One", Steps: []int{1, 3}, Minutes: 2}, {Name: "Two", Steps: []int{3, 4}, Minutes: 1}}, // overlap
	} {
		l := practiceLab()
		l.Sections = bad
		ps := preparePractice("x", l)
		if len(ps) == 0 || ps[0].Severity != SevWarning || !strings.HasPrefix(ps[0].Msg, "sections:") {
			t.Errorf("%+v: %+v", bad, ps)
		}
		// falls back to the prompt headers
		if len(l.Sections) != 2 || l.Sections[0].Name != "Section A: Quant" {
			t.Errorf("fallback %+v", l.Sections)
		}
	}

	l = practiceLab()
	l.Sections = []LabSection{{Name: "All", Steps: []int{1, 4}, Minutes: 9}}
	if ps := preparePractice("x", l); len(ps) != 1 || !strings.Contains(ps[0].Msg, "more than time_limit_minutes") {
		t.Fatalf("long sections: %+v", ps)
	}

	plus, minus := 2.0, -0.5
	pos := 0.5
	l = practiceLab()
	l.Marking = &Marking{Correct: &minus, Wrong: &pos, Blank: &plus}
	ps := preparePractice("x", l)
	if len(ps) != 3 {
		t.Fatalf("bad marking: %+v", ps)
	}
	if sc := l.Scoring(); sc != (Scoring{Correct: 1}) {
		t.Fatalf("bad marking falls back to defaults: %+v", sc)
	}

	// sections and marking on a non-practice lab are warned about
	lib, _, _ := Load(fixture, Options{NoD2: true})
	o := *lib.Lessons["linux-files"].Lab
	o.Marking = &Marking{Correct: &plus}
	o.Sections = []LabSection{{Name: "A", Steps: []int{1, 1}, Minutes: 1}}
	if ps := preparePractice("x", &o); len(ps) != 2 {
		t.Fatalf("non-practice: %+v", ps)
	}
}

func TestDeriveSectionsPartial(t *testing.T) {
	l := practiceLab()
	l.Steps[3].Prompt = strings.SplitN(l.Steps[3].Prompt, "\n", 2)[1] // drop one header
	ps := preparePractice("x", l)
	if len(l.Sections) != 0 || len(ps) != 1 || !strings.Contains(ps[0].Msg, "only 3 of 4") {
		t.Fatalf("partial headers: %+v %+v", l.Sections, ps)
	}
}

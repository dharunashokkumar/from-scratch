package main

import (
	"bytes"
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
)

func TestCreateUserCommand(t *testing.T) {
	t.Setenv("FS_DATABASE_URL", pgtest.URL(t))
	cmd := func(args ...string) (int, string, string) {
		var out, errb bytes.Buffer
		code := run(append([]string{"create-user"}, args...), &out, &errb)
		return code, out.String(), errb.String()
	}
	code, out, errs := cmd("--email", "Owner@x.dev", "--name", "Owner", "--owner")
	if code != 0 || len(strings.TrimSpace(out)) != 24 || strings.Count(out, "\n") != 1 {
		t.Fatalf("owner: %d, %d bytes on stdout, %s", code, len(out), errs)
	}
	if strings.Contains(errs, strings.TrimSpace(out)) {
		t.Fatal("the password must be printed only once, on stdout")
	}
	if code, out, errs := cmd("--email", "b@x.dev", "--name", "B", "--owner"); code != 1 || out != "" || !strings.Contains(errs, "owner already exists") {
		t.Fatalf("second owner: %d %q %s", code, out, errs)
	}
	if code, out, _ := cmd("--email", "owner@x.dev", "--name", "B"); code != 1 || out != "" {
		t.Fatalf("same email: %d %q", code, out)
	}
	if code, _, errs := cmd("--email", "b@x.dev", "--name", "B"); code != 0 || !strings.Contains(errs, "(learner)") {
		t.Fatalf("learner: %d %s", code, errs)
	}
	for _, args := range [][]string{{}, {"--email", "c@x.dev"}, {"--name", "C"}, {"--email", "c@x.dev", "--name", "C", "extra"}, {"--bogus"}} {
		if code, _, _ := cmd(args...); code != 2 {
			t.Errorf("%v: exit %d, want 2", args, code)
		}
	}
}

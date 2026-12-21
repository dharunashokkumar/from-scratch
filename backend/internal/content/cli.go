package content

import (
	"fmt"
	"io"
	"os/exec"
)

// RunValidate loads root (with d2 at d2Path, "" = PATH), prints one
// "path: severity: msg" line per problem and a summary line, and returns
// the process exit code: 1 if there are errors (or root cannot be read),
// else 0. Used by `fromscratch-server validate-content [dir]`.
func RunValidate(root string, d2Path string, w io.Writer) int {
	opts := Options{D2Path: d2Path}
	r := newD2Renderer(opts)
	if !r.available() {
		if d2Path != "" {
			fmt.Fprintf(w, "note: d2 not found at %s; diagrams not compiled\n", d2Path)
		} else if _, err := exec.LookPath("d2"); err != nil {
			fmt.Fprintln(w, "note: d2 not on PATH; diagrams not compiled")
		}
	}
	lib, ps, err := Load(root, opts)
	if err != nil {
		fmt.Fprintf(w, "%s: error: %v\n", root, err)
		fmt.Fprintln(w, "0 tracks, 0 lessons, 1 errors, 0 warnings")
		return 1
	}
	for _, p := range ps {
		fmt.Fprintf(w, "%s: %s: %s\n", p.Path, p.Severity, oneLine(p.Msg))
	}
	e, wn := CountProblems(ps)
	fmt.Fprintf(w, "%d tracks, %d lessons, %d errors, %d warnings\n", len(lib.Tracks), len(lib.Lessons), e, wn)
	if e > 0 {
		return 1
	}
	return 0
}

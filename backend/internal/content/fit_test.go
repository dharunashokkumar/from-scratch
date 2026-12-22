package content

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestFlipDirection(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{"direction: right\na -> b", "direction: down\na -> b"},
		{"# note\ndirection:  left # x\na", "# note\ndirection:  down # x\na"},
		{"direction: down\na", "direction: right\na"},
		{"a -> b", "direction: right\na -> b"},
		{"box: {\n  direction: right\n}", "direction: right\nbox: {\n  direction: right\n}"},
	} {
		if got := flipDirection(c.in); got != c.want {
			t.Errorf("flipDirection(%q) = %q, want %q", c.in, got, c.want)
		}
	}
}

// A stand-in d2 draws at a width that depends on layout and direction.
func TestFitKeepsWideDiagramsReadable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs a shell script")
	}
	t.Parallel()
	script := `#!/bin/sh
src=$(cat); dir=down
case "$src" in *"direction: right"*) dir=right;; esac
eval w=\$$(echo "$1" | cut -d= -f2)_$dir
[ "$w" = 0 ] && { echo "err: no" >&2; exit 1; }
echo "<svg viewBox=\"0 0 $w 10\"></svg>"
`
	for _, c := range []struct {
		name, vars string
		want       float64
	}{
		{"fits as written", "dagre_right=900 dagre_down=300 elk_right=1 elk_down=1", 900},
		{"other direction fits", "dagre_right=3000 dagre_down=700 elk_right=1 elk_down=1", 700},
		{"elk fits", "dagre_right=3000 dagre_down=2000 elk_right=1 elk_down=1200", 1200},
		{"nothing fits: narrowest", "dagre_right=3000 dagre_down=2000 elk_right=2500 elk_down=2600", 2000},
		{"a failing layout is skipped", "dagre_right=3000 dagre_down=0 elk_right=1100 elk_down=0", 1100},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := filepath.Join(t.TempDir(), "d2")
			body := strings.Replace(script, "\n", "\n"+strings.ReplaceAll(c.vars, " ", "\n")+"\n", 1)
			if err := os.WriteFile(bin, []byte(body), 0o755); err != nil {
				t.Fatal(err)
			}
			r := &d2Renderer{bin: bin, timeout: 5 * time.Second}
			out, err := r.fit("direction: right\na -> b")
			if err != nil || svgWidth(out) != c.want {
				t.Fatalf("width %v, err %v; want %v", svgWidth(out), err, c.want)
			}
		})
	}
}

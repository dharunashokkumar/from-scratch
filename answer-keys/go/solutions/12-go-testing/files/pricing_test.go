package pricing

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSlug(t *testing.T) {
	tests := []struct {
		name, in, want string
	}{
		{"simple", "rice", "rice"},
		{"mixed case", "Rice 1KG", "rice-1kg"},
		{"edges and punctuation", "  Ravi's  Shop!! ", "ravi-s-shop"},
		{"double space", "dal  500g", "dal-500g"},
		{"only symbols", "!!!", ""},
		{"empty", "", ""},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			if got := Slug(tc.in); got != tc.want {
				t.Errorf("Slug(%q) = %q, want %q", tc.in, got, tc.want)
			}
		})
	}
}

func TestDiscount(t *testing.T) {
	tests := []struct {
		name           string
		paise, percent int
		want           int
		wantErr        bool
	}{
		{"ten percent", 1000, 10, 900, false},
		{"rounds down", 999, 10, 900, false},
		{"zero percent", 500, 0, 500, false},
		{"hundred percent", 500, 100, 0, false},
		{"negative", 500, -1, 0, true},
		{"over hundred", 500, 101, 0, true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := Discount(tc.paise, tc.percent)
			if tc.wantErr {
				if !errors.Is(err, ErrBadPercent) {
					t.Fatalf("Discount(%d, %d) error = %v, want one wrapping ErrBadPercent", tc.paise, tc.percent, err)
				}
				return
			}
			if err != nil {
				t.Fatalf("Discount(%d, %d) unexpected error: %v", tc.paise, tc.percent, err)
			}
			if got != tc.want {
				t.Errorf("Discount(%d, %d) = %d, want %d", tc.paise, tc.percent, got, tc.want)
			}
		})
	}
}

func ExampleFormatPaise() {
	fmt.Println(FormatPaise(1250))
	fmt.Println(FormatPaise(1205))
	fmt.Println(FormatPaise(5))
	// Output:
	// Rs 12.50
	// Rs 12.05
	// Rs 0.05
}

// readFile is a test helper: t.Helper makes failures point at the caller's line.
func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(data)
}

func TestSaveReceipt(t *testing.T) {
	dir := t.TempDir()

	path, err := SaveReceipt(dir, []string{"Rice 130.00", "Soap 119.97"})
	if err != nil {
		t.Fatalf("SaveReceipt: %v", err)
	}
	if want := filepath.Join(dir, "receipt.txt"); path != want {
		t.Errorf("path = %q, want %q", path, want)
	}
	if got, want := readFile(t, path), "Rice 130.00\nSoap 119.97\n"; got != want {
		t.Errorf("file = %q, want %q", got, want)
	}

	if _, err := SaveReceipt(t.TempDir(), nil); !errors.Is(err, ErrEmptyReceipt) {
		t.Errorf("no lines: err = %v, want ErrEmptyReceipt", err)
	}

	if _, err := SaveReceipt(filepath.Join(dir, "nope"), []string{"x"}); err == nil {
		t.Error("missing directory: want an error, got nil")
	}
}

func BenchmarkSlug(b *testing.B) {
	for b.Loop() {
		Slug("  Ravi's  Shop!! ")
	}
}

func FuzzSlug(f *testing.F) {
	for _, seed := range []string{"Rice 1kg", "  Ravi's  Shop!! ", "", "---", "a  b"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, s string) {
		got := Slug(s)
		if strings.Contains(got, "--") || strings.HasPrefix(got, "-") || strings.HasSuffix(got, "-") {
			t.Fatalf("Slug(%q) = %q: bad dashes", s, got)
		}
		for _, r := range got {
			if !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9' || r == '-') {
				t.Fatalf("Slug(%q) = %q: contains %q", s, got, r)
			}
		}
		if again := Slug(got); again != got {
			t.Fatalf("Slug is not idempotent: Slug(%q) = %q, Slug(that) = %q", s, got, again)
		}
	})
}

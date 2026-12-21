// Package practice runs aptitude-style practice sets in the browser: it
// grades answers with the same salted fingerprint the lab's own `lab-hash`
// helper prints, keeps timed attempts (whole set and back-to-back sections)
// and scores them with the lab's marking.
package practice

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"strings"
)

// Normalize ports the normalisation of the lab-hash script line by line:
//
//	v=$(head -n1 "$f" | tr 'A-Z' 'a-z' | tr -d ' \t\r,()')
//	v=$(printf '%s' "$v" | sed -E -e 's/\xe2\x82\xb9//g' -e 's/^rs\.?//' -e 's/%$//' -e 's/^option//' -e 's/^(-?)0+([0-9])/\1\2/')
//	if printf '%s' "$v" | grep -Eq '^-?[0-9]*\.[0-9]+$'; then
//	  v=$(printf '%s' "$v" | sed -E -e 's/0+$//' -e 's/\.$//' -e 's/^(-?)\./\10./')
//	fi
//
// The script works on bytes; so does this (only ASCII A-Z is lowered).
func Normalize(raw string) string {
	// head -n1
	v, _, _ := strings.Cut(raw, "\n")
	// tr 'A-Z' 'a-z' | tr -d ' \t\r,()'
	b := make([]byte, 0, len(v))
	for i := 0; i < len(v); i++ {
		c := v[i]
		switch {
		case c >= 'A' && c <= 'Z':
			b = append(b, c+('a'-'A'))
		case c == ' ', c == '\t', c == '\r', c == ',', c == '(', c == ')':
		default:
			b = append(b, c)
		}
	}
	v = string(b)
	// sed -E -e 's/\xe2\x82\xb9//g'  (every rupee sign)
	v = strings.ReplaceAll(v, "\u20b9", "")
	// -e 's/^rs\.?//'
	if strings.HasPrefix(v, "rs") {
		v = strings.TrimPrefix(strings.TrimPrefix(v, "rs"), ".")
	}
	// -e 's/%$//'
	v = strings.TrimSuffix(v, "%")
	// -e 's/^option//'
	v = strings.TrimPrefix(v, "option")
	// -e 's/^(-?)0+([0-9])/\1\2/'
	v = reLeadZeros.ReplaceAllString(v, "$1$2")
	// if grep -Eq '^-?[0-9]*\.[0-9]+$'
	if reDecimal.MatchString(v) {
		v = strings.TrimRight(v, "0")   // s/0+$//
		v = strings.TrimSuffix(v, ".")  // s/\.$//
		if strings.HasPrefix(v, "-.") { // s/^(-?)\./\10./
			v = "-0." + v[2:]
		} else if strings.HasPrefix(v, ".") {
			v = "0." + v[1:]
		}
	}
	return v
}

var (
	reLeadZeros = regexp.MustCompile(`^(-?)0+([0-9])`)
	reDecimal   = regexp.MustCompile(`^-?[0-9]*\.[0-9]+$`)
)

// Hash is what `lab-hash n` prints for a saved answer raw: the first 16 hex
// characters of sha256("<salt>|NN|<normalised answer>"). salt is the lab's
// PracticeSalt (e.g. "fs-apt:<lab id>").
func Hash(salt string, n int, raw string) string {
	sum := sha256.Sum256([]byte(fmt.Sprintf("%s|%02d|%s", salt, n, Normalize(raw))))
	return hex.EncodeToString(sum[:])[:16]
}

// Blank reports whether raw counts as no answer: the terminal helper saves
// nothing for an empty answer, so the web treats a blank first line the same.
func Blank(raw string) bool {
	first, _, _ := strings.Cut(raw, "\n")
	return strings.TrimSpace(first) == ""
}

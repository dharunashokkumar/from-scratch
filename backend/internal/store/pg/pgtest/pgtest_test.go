package pgtest_test

import (
	"strings"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

func TestURLFreshDatabases(t *testing.T) {
	a, b := pgtest.URL(t), pgtest.URL(t)
	if a == b || !strings.Contains(a, "/t_") {
		t.Fatalf("urls not fresh: %s %s", a, b)
	}
	s := pgtest.Store(t)
	if n, err := s.CountUsers(t.Context()); err != nil || n != 0 {
		t.Fatalf("CountUsers = %d, %v", n, err)
	}
}

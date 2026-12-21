package pg_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"github.com/dharunashokkumar/from-scratch/backend/internal/store"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/pg/pgtest"
	"github.com/dharunashokkumar/from-scratch/backend/internal/store/storetest"
)

func TestMain(m *testing.M) { pgtest.Main(m) }

func TestConformance(t *testing.T) {
	storetest.Run(t, func(t *testing.T) store.Store { return pgtest.Store(t) })
}

func TestMigrateIdempotent(t *testing.T) {
	ctx := context.Background()
	url := pgtest.URL(t)
	s, err := pg.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if err := s.Migrate(ctx); err != nil {
		t.Fatal(err)
	}
	if err := s.Migrate(ctx); err != nil {
		t.Fatalf("second migrate: %v", err)
	}
	if err := pg.MigrateURL(ctx, url); err != nil {
		t.Fatalf("MigrateURL: %v", err)
	}
	migs, err := pg.Migrations()
	if err != nil {
		t.Fatal(err)
	}
	if len(migs) == 0 || migs[0].Version != "0001_init" {
		t.Fatalf("migrations = %+v", migs)
	}
	var n int
	if err := s.Pool().QueryRow(ctx, "SELECT count(*) FROM schema_migrations").Scan(&n); err != nil {
		t.Fatal(err)
	}
	if n != len(migs) {
		t.Fatalf("schema_migrations rows = %d, want %d", n, len(migs))
	}
	var v string
	if err := s.Pool().QueryRow(ctx, "SELECT version FROM schema_migrations ORDER BY version LIMIT 1").Scan(&v); err != nil {
		t.Fatal(err)
	}
	if v != "0001_init" {
		t.Fatalf("version = %q", v)
	}
}

func TestMigrateConcurrent(t *testing.T) {
	ctx := context.Background()
	url := pgtest.URL(t)
	var wg sync.WaitGroup
	errs := make([]error, 5)
	for i := range errs {
		wg.Add(1)
		go func() {
			defer wg.Done()
			errs[i] = pg.MigrateURL(ctx, url)
		}()
	}
	wg.Wait()
	for _, err := range errs {
		if err != nil {
			t.Fatal(err)
		}
	}
	s, err := pg.Open(ctx, url)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	if _, err := s.CountUsers(ctx); err != nil {
		t.Fatal(err)
	}
}

func TestDeleteUserCascades(t *testing.T) {
	ctx := context.Background()
	s := pgtest.Store(t)
	u := &store.User{Email: "gone@example.com"}
	if err := s.CreateUser(ctx, u); err != nil {
		t.Fatal(err)
	}
	if err := s.CreateJob(ctx, &store.Job{UserID: u.ID, Kind: store.JobAsk}); err != nil {
		t.Fatal(err)
	}
	if err := s.AddChangelog(ctx, &store.ChangelogEntry{UserID: &u.ID, Kind: "system", Summary: "x"}); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Pool().Exec(ctx, "DELETE FROM users WHERE id = $1", u.ID); err != nil {
		t.Fatal(err)
	}
	jobs, err := s.ListJobs(ctx, u.ID, 0)
	if err != nil || len(jobs) != 0 {
		t.Fatalf("jobs after delete: %v %v", jobs, err)
	}
	cl, err := s.ListChangelog(ctx, 0)
	if err != nil || len(cl) != 1 || cl[0].UserID != nil {
		t.Fatalf("changelog after delete: %+v %v", cl, err)
	}
	if _, err := s.UserByID(ctx, u.ID); !errors.Is(err, store.ErrNotFound) {
		t.Fatalf("UserByID: %v", err)
	}
}

func TestOpenBadURL(t *testing.T) {
	if _, err := pg.Open(context.Background(), "postgres://nobody@127.0.0.1:1/x?connect_timeout=1"); err == nil {
		t.Fatal("expected error")
	}
}

// Package notes stores Anu's notes (and Ravi's product stock) in PostgreSQL
// through database/sql.
package notes

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the driver named "pgx"
)

// ErrNotFound is what callers see when a row does not exist.
var ErrNotFound = errors.New("not found")

// ErrNotEnoughStock is returned by MoveStock when the source has too little.
var ErrNotEnoughStock = errors.New("not enough stock")

// Note is one row of the notes table. Tag is nil when the column is NULL.
type Note struct {
	ID        int64
	Title     string
	Body      string
	Tag       *string
	CreatedAt time.Time
}

// Open opens the pool, sets its limits and pings the database.
func Open(ctx context.Context, dsn string) (*sql.DB, error) {
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		return nil, err
	}
	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)
	db.SetConnMaxLifetime(30 * time.Minute)
	pctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	if err := db.PingContext(pctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}
	return db, nil
}

// NoteStore is the data layer for notes.
type NoteStore struct {
	db *sql.DB
}

// NewNoteStore wraps a pool.
func NewNoteStore(db *sql.DB) *NoteStore {
	return &NoteStore{db: db}
}

const noteCols = `id, title, body, tag, created_at`

// Create inserts a note.
func (s *NoteStore) Create(ctx context.Context, title, body string, tag *string) (Note, error) {
	n := Note{Title: title, Body: body, Tag: tag}
	err := s.db.QueryRowContext(ctx,
		`INSERT INTO notes (title, body, tag) VALUES ($1, $2, $3) RETURNING id, created_at`,
		title, body, tag).Scan(&n.ID, &n.CreatedAt)
	if err != nil {
		return Note{}, fmt.Errorf("insert note: %w", err)
	}
	return n, nil
}

// Get returns one note, or ErrNotFound.
func (s *NoteStore) Get(ctx context.Context, id int64) (Note, error) {
	var n Note
	err := s.db.QueryRowContext(ctx, `SELECT `+noteCols+` FROM notes WHERE id = $1`, id).
		Scan(&n.ID, &n.Title, &n.Body, &n.Tag, &n.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Note{}, ErrNotFound
	}
	if err != nil {
		return Note{}, fmt.Errorf("get note %d: %w", id, err)
	}
	return n, nil
}

func scanNotes(rows *sql.Rows) ([]Note, error) {
	defer rows.Close()
	notes := []Note{}
	for rows.Next() {
		var n Note
		if err := rows.Scan(&n.ID, &n.Title, &n.Body, &n.Tag, &n.CreatedAt); err != nil {
			return nil, err
		}
		notes = append(notes, n)
	}
	return notes, rows.Err()
}

// List returns every note, oldest first.
func (s *NoteStore) List(ctx context.Context) ([]Note, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+noteCols+` FROM notes ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("list notes: %w", err)
	}
	return scanNotes(rows)
}

func affectedOne(res sql.Result) error {
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// Update changes title and body.
func (s *NoteStore) Update(ctx context.Context, id int64, title, body string) error {
	res, err := s.db.ExecContext(ctx, `UPDATE notes SET title = $1, body = $2 WHERE id = $3`, title, body, id)
	if err != nil {
		return fmt.Errorf("update note %d: %w", id, err)
	}
	return affectedOne(res)
}

// Delete removes a note.
func (s *NoteStore) Delete(ctx context.Context, id int64) error {
	res, err := s.db.ExecContext(ctx, `DELETE FROM notes WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("delete note %d: %w", id, err)
	}
	return affectedOne(res)
}

// FindByTitle returns notes with exactly this title.
func (s *NoteStore) FindByTitle(ctx context.Context, title string) ([]Note, error) {
	rows, err := s.db.QueryContext(ctx, `SELECT `+noteCols+` FROM notes WHERE title = $1 ORDER BY id`, title)
	if err != nil {
		return nil, fmt.Errorf("find notes: %w", err)
	}
	return scanNotes(rows)
}

// MoveStock moves qty units between products in one transaction.
func (s *NoteStore) MoveStock(ctx context.Context, fromID, toID int64, qty int) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // no-op after Commit

	var have int
	err = tx.QueryRowContext(ctx, `SELECT stock FROM products WHERE id = $1 FOR UPDATE`, fromID).Scan(&have)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return err
	}
	if have < qty {
		return ErrNotEnoughStock
	}
	if _, err := tx.ExecContext(ctx, `UPDATE products SET stock = stock - $1 WHERE id = $2`, qty, fromID); err != nil {
		return err
	}
	res, err := tx.ExecContext(ctx, `UPDATE products SET stock = stock + $1 WHERE id = $2`, qty, toID)
	if err != nil {
		return err
	}
	if err := affectedOne(res); err != nil {
		return err
	}
	return tx.Commit()
}

package ledger

import (
	"database/sql"
	"errors"
	"time"
)

var ErrNotFound = errors.New("not found")

var ErrConflict = errors.New("conflict")

type Store struct {
	DB *sql.DB
	tx *sql.Tx // set inside InTx; every query then runs on it
}

type querier interface {
	Exec(query string, args ...any) (sql.Result, error)
	Query(query string, args ...any) (*sql.Rows, error)
	QueryRow(query string, args ...any) *sql.Row
}

// db is where queries run: the open transaction inside InTx, else the pool.
// The pool has one connection, so code inside InTx must never use s.DB.
func (s *Store) db() querier {
	if s.tx != nil {
		return s.tx
	}
	return s.DB
}

// InTx runs fn on a Store bound to one database transaction and commits only
// if fn returns nil. Called inside another InTx, it joins that transaction.
func (s *Store) InTx(fn func(*Store) error) error {
	if s.tx != nil {
		return fn(s)
	}
	tx, err := s.DB.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err := fn(&Store{DB: s.DB, tx: tx}); err != nil {
		return err
	}
	return tx.Commit()
}

func now() string { return time.Now().UTC().Format(time.RFC3339) }

func laPaz() *time.Location {
	loc, err := time.LoadLocation("America/La_Paz")
	if err != nil {
		return time.FixedZone("America/La_Paz", -4*3600)
	}
	return loc
}

func validMonth(m string) bool {
	_, err := time.Parse("2006-01", m)
	return err == nil && len(m) == 7
}

func monthEnd(m string) string {
	t, err := time.Parse("2006-01", m)
	if err != nil {
		return m + "-28"
	}
	next := t.AddDate(0, 1, 0)
	last := next.AddDate(0, 0, -1)
	return last.Format("2006-01-02")
}

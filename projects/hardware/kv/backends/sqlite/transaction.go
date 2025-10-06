package sqlite

import (
	"database/sql"
	"fmt"

	sq "github.com/Masterminds/squirrel"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/kv"
)

// Transaction implements `kv.Transaction`.
type Transaction struct {
	db *Database
	sq sq.StatementBuilderType
}

var _ kv.RWTransaction = (*Transaction)(nil)

// Set implements `kv.Transaction`.
func (tx *Transaction) Set(e *kv.Entry) error {
	if len(e.Key) == 0 {
		return fmt.Errorf("key is required")
	}

	var expiresAt *uint64
	if e.ExpiresAt > 0 {
		expiresAt = &e.ExpiresAt
	}

	_, err := tx.sq.
		Insert(kvTableName).
		Columns("k", "v", "expires_at").
		Values(e.Key, e.Value, expiresAt).
		Suffix("ON CONFLICT DO UPDATE SET v=excluded.v, expires_at=excluded.expires_at").
		Exec()
	if err != nil {
		return errors.Wrapf(err, "sql exec")
	}

	return nil
}

// Delete implements `kv.Transaction`.
func (tx *Transaction) Delete(k kv.Key) error {
	_, err := tx.sq.
		Delete(kvTableName).
		Where("k = ?", k).
		Exec()
	if err != nil {
		return errors.Wrapf(err, "sql exec")
	}

	return nil
}

// Get implements `kv.Transaction`.
func (tx *Transaction) Get(k kv.Key) (*kv.Entry, error) {
	e := &kv.Entry{}
	var expiresAt sql.NullInt64

	err := tx.sq.
		Select("k", "v", "expires_at").
		From(kvTableName).
		Where(
			"k = ? AND (expires_at IS NULL OR expires_at > ?)",
			k,
			tx.db.tsNow(),
		).
		QueryRow().
		Scan(&e.Key, &e.Value, &expiresAt)
	if err != nil {
		return nil, errors.Wrapf(mapNotFound(err), "sql scan row")
	}

	if expiresAt.Valid {
		e.ExpiresAt = kv.UnixTimestamp(expiresAt.Int64)
	}

	return e, nil
}

// ScanFromPrefix implements `kv.Transaction`.
func (tx *Transaction) ScanFromPrefix(prefix kv.Key, iter kv.ScanIterator) error {
	// we can't compare against nulls is SQL
	if prefix == nil {
		prefix = kv.Key{}
	}

	rows, err := tx.sq.
		Select("k", "v", "expires_at").
		From(kvTableName).
		Where(
			"k >= ? AND (expires_at IS NULL OR expires_at > ?)",
			prefix,
			tx.db.tsNow(),
		).
		OrderBy("k ASC").
		Query()
	if err != nil {
		return errors.Wrapf(err, "sql query")
	}
	defer rows.Close()

	for rows.Next() {
		e := &kv.Entry{}
		var expiresAt sql.NullInt64

		err = rows.Scan(&e.Key, &e.Value, &expiresAt)
		if err != nil {
			return errors.Wrapf(err, "sql scan")
		}

		if expiresAt.Valid {
			e.ExpiresAt = kv.UnixTimestamp(expiresAt.Int64)
		}

		needMore, err := iter.HandleNext(e)
		if err != nil {
			return err
		}

		if !needMore {
			break
		}
	}

	err = rows.Err()
	if err != nil {
		return errors.Wrapf(err, "sql rows err")
	}

	return nil
}

func mapNotFound(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return kv.ErrNotFound
	}

	return err
}

package sqlite

import (
	"database/sql"

	sq "github.com/Masterminds/squirrel"
	"github.com/pkg/errors"
)

// CleanupExpiredRecords removes all TTL-expired records from the database.
func (db *Database) CleanupExpiredRecords() (int, error) {
	var affected int64
	err := db.runSqliteTX(func(tx *sql.Tx) error {
		res, err := sq.
			Delete(kvTableName).
			Where("expires_at <= ?", db.tsNow()).
			RunWith(tx).
			Exec()
		if err != nil {
			return errors.Wrapf(err, "sql exec")
		}

		affected, err = res.RowsAffected()
		if err != nil {
			return errors.Wrapf(err, "sql rows affected")
		}

		return nil
	}, false)
	if err != nil {
		return 0, err
	}

	return int(affected), nil
}

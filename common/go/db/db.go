package db

import (
	"database/sql"

	"contrib.go.opencensus.io/integrations/ocsql"
)

// OpenDB opens database connection
func OpenDB(driver, connStr string) (*sql.DB, error) {
	driverName, err := ocsql.Register(driver, ocsql.WithAllTraceOptions())
	if err != nil {
		return nil, err
	}

	db, err := sql.Open(driverName, connStr)
	if err != nil {
		return nil, err
	}

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(2)

	err = db.Ping()
	return db, err
}

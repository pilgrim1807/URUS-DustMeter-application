package migrate

import (
	"database/sql"
	"fmt"

	_ "github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/database/mysql"
	_ "github.com/golang-migrate/migrate/source/file"
	mig "urus.city/common/go/migrate"
)

func MaybeMigrate(assertVersion mig.Version, dsn string, opts ...mig.Option) error {
	db, err := sql.Open("mysql", fmt.Sprintf("%v?parseTime=true&multiStatements=true", dsn))
	if err != nil {
		return err
	}
	defer db.Close()

	driver, err := mysql.WithInstance(db, &mysql.Config{})
	if err != nil {
		return err
	}

	return mig.MaybeMigrate(assertVersion, "mysql", driver, opts...)
}

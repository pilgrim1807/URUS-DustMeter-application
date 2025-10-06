package postgresql

import (
	"database/sql"
	"fmt"
	"net/url"
	"strconv"
	"strings"

	"github.com/kelseyhightower/envconfig"

	// PostgreSQL driver
	_ "github.com/lib/pq"

	validation "github.com/go-ozzo/ozzo-validation/v4"

	dbcommon "urus.city/common/go/db"
)

// PostgresParams type
type PostgresParams struct {
	PGHost string `envconfig:"PG_HOST" required:"true" json:"PG_HOST"`
	PGPort uint16 `envconfig:"PG_PORT" required:"true" json:"PG_PORT"`

	PGUser     string `envconfig:"PG_USER" required:"true" json:"PG_USER"`
	PGPassword string `envconfig:"PG_DB_PASSWORD" secret:"true" json:"PG_DB_PASSWORD"`

	PGDBName string `envconfig:"PG_DB_NAME" required:"true" json:"PG_DB_NAME"`

	PGSSLMode  string `envconfig:"PG_SSLMODE" json:"PG_SSLMODE"`
	PGTimezone string `envconfig:"PG_TIMEZONE" default:"UTC" json:"PG_TIMEZONE"`
}

// Validate ...
func (p PostgresParams) Validate() error {
	return validation.ValidateStruct(&p,
		validation.Field(&p.PGHost, validation.Required),
		validation.Field(&p.PGPort, validation.Required),
		validation.Field(&p.PGUser, validation.Required),
		validation.Field(&p.PGDBName, validation.Required),
	)
}

// OpenDB ...
func OpenDB(params PostgresParams) (*sql.DB, error) {
	return dbcommon.OpenDB("postgres", params.DSN())
}

// OpenDBFromEnv ...
func OpenDBFromEnv(prefix string) (*sql.DB, error) {
	cfg, err := PostgresParamsFronEnv(prefix)
	if err != nil {
		return nil, err
	}

	return OpenDB(cfg)
}

// DSN provides valid PostgreSQL DSN
func (p PostgresParams) DSN() string {
	return fmt.Sprintf(
		"user='%s' password='%s' dbname='%s' sslmode='%s' timezone='%s' host='%s' port='%d'",
		p.PGUser, p.PGPassword, p.PGDBName, specificOrDefaultSSLMode(p.PGSSLMode), p.PGTimezone, p.PGHost, p.PGPort,
	)
}

// PostgresParamsFronEnv returns PostgresParams based on environment variables
func PostgresParamsFronEnv(prefix string) (PostgresParams, error) {
	var cfg PostgresParams
	err := envconfig.Process(prefix, &cfg)
	return cfg, err
}

// PostgresParamsFromURL ...
func PostgresParamsFromURL(urlstr string) (PostgresParams, error) {
	u, err := url.Parse(urlstr)
	if err != nil {
		return PostgresParams{}, nil
	}

	params := u.Query()

	password, _ := u.User.Password()

	port, err := strconv.Atoi(u.Port())
	if err != nil {
		return PostgresParams{}, err
	}

	return PostgresParams{
		PGUser:     u.User.Username(),
		PGPassword: password,
		PGHost:     u.Hostname(),
		PGPort:     uint16(port),
		PGDBName:   strings.TrimLeft(u.Path, "/"),
		PGSSLMode:  params.Get("sslmode"),
		PGTimezone: params.Get("timezone"),
	}, nil
}

// DropDB ...
func DropDB(params PostgresParams) error {
	dbname := params.PGDBName
	params.PGDBName = ""
	db, err := OpenDB(params)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(fmt.Sprintf("DROP DATABASE IF EXISTS %s", dbname))
	if err != nil {
		return err
	}

	return nil
}

// CreateDB ...
func CreateDB(params PostgresParams) error {
	dbname := params.PGDBName
	params.PGDBName = ""
	db, err := OpenDB(params)
	if err != nil {
		return err
	}
	defer db.Close()

	_, err = db.Exec(fmt.Sprintf("CREATE DATABASE %s", dbname))
	if err != nil {
		return err
	}

	return nil
}

func specificOrDefaultSSLMode(sslmode string) string {
	if sslmode == "" {
		return "disable"
	}
	return sslmode
}

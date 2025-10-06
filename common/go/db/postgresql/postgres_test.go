package postgresql

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestPostgresParamsFromURL(t *testing.T) {
	r := require.New(t)

	res, err := PostgresParamsFromURL("postgres://admin:secret@host.com:12345/mydb?sslmode=disable&timezone=MSK")
	r.NoError(err)

	exp := PostgresParams{
		PGUser:     "admin",
		PGPassword: "secret",
		PGHost:     "host.com",
		PGPort:     12345,
		PGDBName:   "mydb",
		PGSSLMode:  "disable",
		PGTimezone: "MSK",
	}

	r.Equal(exp, res)
}

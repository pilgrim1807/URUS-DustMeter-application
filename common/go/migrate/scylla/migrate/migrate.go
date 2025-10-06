package migrate

import (
	"github.com/golang-migrate/migrate/database/cassandra"

	mig "urus.city/common/go/migrate"
)

func MaybeMigrate(assertVersion mig.Version, url string, opts ...mig.Option) error {
	c := new(cassandra.Cassandra)

	driver, err := c.Open(url)
	if err != nil {
		return err
	}

	defer c.Close()

	return mig.MaybeMigrate(assertVersion, "scylla", driver, opts...)
}

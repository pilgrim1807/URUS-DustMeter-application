package scylladb

import (
	"time"

	"github.com/gocql/gocql"

	validation "github.com/go-ozzo/ozzo-validation/v4"
)

// ScyllaParams type
type ScyllaParams struct {
	ScyllaHosts    []string `envconfig:"SCYLLA_HOSTS" json:"SCYLLA_HOSTS"`
	ScyllaPort     uint16   `envconfig:"SCYLLA_PORT" json:"SCYLLA_PORT"`
	ScyllaKeyspace string   `envconfig:"SCYLLA_KEYSPACE" json:"SCYLLA_KEYSPACE"`
}

// Validate is used for ScyllaParams validation
func (c ScyllaParams) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.ScyllaHosts, validation.Required),
		validation.Field(&c.ScyllaPort, validation.Required),
		validation.Field(&c.ScyllaKeyspace, validation.Required),
	)
}

// ClusterConfigFromScyllaParams generates GoCQLs Cluster Config instance from params
func ClusterConfigFromScyllaParams(sp ScyllaParams) *gocql.ClusterConfig {
	cluster := gocql.NewCluster(sp.ScyllaHosts...)
	cluster.Port = int(sp.ScyllaPort)
	cluster.Keyspace = sp.ScyllaKeyspace
	cluster.Consistency = gocql.LocalQuorum
	cluster.Timeout = 5 * time.Second
	cluster.ConnectTimeout = 5 * time.Second

	return cluster
}

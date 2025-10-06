package images

// Project-wide constants
const (
	// PostgreSQLImage contains Docker image name for PostgreSQL used for tests
	PostgreSQLImage = "registry.svc.urusit.com/infra/containers/applications/postgres:5162"

	// ScyllaDBImage contains Docker image name for ScyllaDB used for tests
	ScyllaDBImage = "scylladb/scylla:5.2.16"

	// RabbitMQImage contains Docker image name for RabbitMQ used for tests
	RabbitMQImage = "rabbitmq:3.8.9"

	// KafkaImage contains Docker image name for Kafka used for tests
	KafkaImage = "registry.svc.urusit.com/infra/containers/applications/kafka:3.5.1-6277"

	// Zookeeper contains Docker image name for Zookeeper used for tests
	ZookeeperImage = "registry.svc.urusit.com/infra/containers/applications/zookeeper:5117"

	// MySQLImage contains Docker image name for MySQL used for tests
	MySQLImage = "mysql:5.7"

	// InfluxDB contains Docker image name for InfuxDB used for tests
	InfluxDB = "influxdb:1.7.7"
)

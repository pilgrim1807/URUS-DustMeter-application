package healthcheck

// DatabaseInstance ...
type DatabaseInstance interface {
	Ping() error
}

// NewPostgreSQLHealthCheck ...
func NewPostgreSQLHealthCheck(db DatabaseInstance) func() bool {
	return func() bool {
		err := db.Ping()
		return err == nil
	}
}

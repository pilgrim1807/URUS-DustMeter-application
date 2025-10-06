module urus.city/common/go/types/timestamp_ms

go 1.24.3

require (
	github.com/gocql/gocql v1.7.0
	github.com/stretchr/testify v1.11.1
	urus.city/common/go/types/time_helpers v0.0.0
)

require (
	github.com/davecgh/go-spew v1.1.2-0.20180830191138-d8f796af33cc // indirect
	github.com/go-ozzo/ozzo-validation/v4 v4.3.0 // indirect
	github.com/golang/snappy v0.0.3 // indirect
	github.com/google/go-intervals v0.0.2 // indirect
	github.com/hailocab/go-hostpool v0.0.0-20160125115350-e80d13ce29ed // indirect
	github.com/lib/pq v1.10.9 // indirect
	github.com/pkg/errors v0.9.1 // indirect
	github.com/pmezard/go-difflib v1.0.1-0.20181226105442-5d4384ee4fb2 // indirect
	gopkg.in/inf.v0 v0.9.1 // indirect
	gopkg.in/yaml.v3 v3.0.1 // indirect
)

replace urus.city/common/go/types/time_helpers => ../time_helpers

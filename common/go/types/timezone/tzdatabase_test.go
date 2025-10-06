package timezone

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestListKnownTimezones(t *testing.T) {
	r := require.New(t)

	tzs := ListKnownTimezones()
	r.Len(tzs, 204)

	// Just in case ....
	r.Contains(tzs, "MSK")
	r.Contains(tzs, "UTC")
	r.Contains(tzs, "GMT")
	r.Contains(tzs, "CET")
	r.Contains(tzs, "Z")
}

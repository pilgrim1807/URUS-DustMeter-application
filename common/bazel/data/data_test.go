package data

import (
	"os"
	"testing"

	log "github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
)

// FIXME: add test with docker container

func TestData(t *testing.T) {
	log.SetLevel(log.TraceLevel)

	r := require.New(t)

	path := Path("common/bazel/data/testdata/testfile")
	info, err := os.Stat(path)
	r.NoError(err)
	r.False(info.IsDir())
}

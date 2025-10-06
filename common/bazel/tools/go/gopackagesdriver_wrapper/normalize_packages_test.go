package main

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestNormalizePackages(t *testing.T) {
	RootPackage = "urus.city"
	DriverScript = "common/bazel/tools/go/gopackagesdriver.sh"

	r := require.New(t)

	res, err := normalizePackages(
		[]string{
			"/Users/ok32/Code/urus/monorepo/projects/ecomon2/common/repositories/metadata_ent/ent/schema",
			"/Users/ok32/Code/urus/monorepo/projects/ecomon2/common/repositories/metadata_ent/ent/../ent/schema",
			"entgo.io/ent",
			"testing",
		},
		"/Users/ok32/Code/urus/monorepo",
	)

	exp := []string{
		"urus.city/projects/ecomon2/common/repositories/metadata_ent/ent/schema",
		"urus.city/projects/ecomon2/common/repositories/metadata_ent/ent/schema",
		"entgo.io/ent",
		"testing",
	}

	r.NoError(err)
	r.Equal(exp, res)
}

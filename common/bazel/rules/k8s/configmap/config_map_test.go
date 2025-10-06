package configmap

import (
	"os"
	"testing"

	"github.com/bazelbuild/rules_go/go/tools/bazel"
	"github.com/samber/lo"
	"github.com/stretchr/testify/require"
)

func TestConfigmapRuleOutput(t *testing.T) {
	r := require.New(t)

	res := lo.Must(os.ReadFile(
		//lint:ignore SA1019 (deprecated)
		lo.Must(bazel.Runfile("common/bazel/rules/k8s/configmap/test_cfg_map.yaml")),
	))

	exp := lo.Must(os.ReadFile(
		//lint:ignore SA1019 (deprecated)
		lo.Must(bazel.Runfile("common/bazel/rules/k8s/configmap/testdata/exp_out.yaml")),
	))

	r.Equal(string(exp), string(res))
}

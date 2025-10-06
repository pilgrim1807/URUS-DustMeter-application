package processor

import (
	"encoding/hex"
	"fmt"
	"testing"
	"time"

	"github.com/samber/lo"
	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

func TestContextHashPathAndStore(t *testing.T) {
	r := require.New(t)

	baseStore := &testStore{"abc"}
	baseKtx := NewContext(baseStore)
	ktx := baseKtx

	r.Equal(baseStore, ktx.Store())

	ktx = ktx.AddHashPathStep(hashable.String("step"))

	r.Equal(
		newPrefixedStore(
			baseStore,

			hex.EncodeToString(hashPath{
				path: []hashable.Hashable{
					hashable.String("step"),
				},
			}.Hashable().Hash(newSHA256HashStrategy().NewHash)),
		),
		ktx.Store(),
	)

	// test nothing changed in the original
	requireEqualContext(r, NewContext(baseStore), baseKtx)
}

func TestContextTopologyPathAndErrors(t *testing.T) {
	r := require.New(t)

	baseKtx := NewContext(nil)
	ktx := baseKtx

	kErr := ktx.ContextualizeError(fmt.Errorf("somerr"))

	r.Equal(
		errctx.AddContext(fmt.Errorf("somerr"), &ErrorContext{ProcPath: ""}),
		kErr,
	)

	ktx = ktx.
		AddTopologyPathStep("step1").
		AddTopologyPathStep("step2")

	kErr = ktx.ContextualizeError(fmt.Errorf("somerr"))

	r.Equal(
		errctx.AddContext(fmt.Errorf("somerr"), &ErrorContext{ProcPath: "step1/step2"}),
		kErr,
	)

	// test nothing changed in the original
	requireEqualContext(r, NewContext(nil), baseKtx)
}

func TestContextSchema(t *testing.T) {
	r := require.New(t)

	baseKtx := NewContext(nil)

	ktx := baseKtx

	r.Len(baseKtx.CurrentSchema(), 0)

	ktx = ktx.WithSchema([]schema.ChannelWithSyncGroups{
		{Channel: "a"},
	})

	r.Equal(
		[]schema.ChannelWithSyncGroups{
			{Channel: "a"},
		},
		ktx.CurrentSchema(),
	)

	// test nothing changed in the original
	requireEqualContext(r, NewContext(nil), baseKtx)
}

func requireEqualContext(r *require.Assertions, exp, act Context) {
	expC := exp.(*processorContext)
	actC := act.(*processorContext)

	r.Equal(expC.schema, actC.schema, "schema differs")
	r.Equal(expC.topologyPath, actC.topologyPath, "topologyPath differs")
	r.Equal(expC.hashPath, actC.hashPath, "hashPath differs")
	r.Equal(expC.baseStore, actC.baseStore, "baseStore differs")
	r.Equal(expC.prefixedStore, actC.prefixedStore, "prefixedStore differs")
	r.ElementsMatch(lo.Keys(expC.exprEnv), lo.Keys(actC.exprEnv), "exprEnv differs")
	r.Equal(expC.logger, actC.logger, "logger differs")
	r.Equal(expC.hashStrategy, actC.hashStrategy, "hashStrategy differs")
}

type testStore struct {
	name string
}

var _ Store = (*testStore)(nil)

func (s *testStore) Put(string, []byte, time.Duration) error {
	panic("not impl")
}

func (s *testStore) Get(string) ([]byte, bool, error) {
	panic("not impl")
}

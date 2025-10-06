package processor

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/require"

	"urus.city/projects/hardware/common/go/errctx"
)

func TestAnnotatedProvider(t *testing.T) {
	r := require.New(t)

	r.Equal(
		"wrap(i-prov)",
		AddName(&testProvider{name: "i-prov"}, "wrap").Name(),
	)

	r.Equal(
		"i-prov",
		AddName(&testProvider{name: "i-prov"}, "").Name(),
	)

	testErr := fmt.Errorf("some f-up")

	prov := AddErrorContext(
		&testProvider{name: "i-prov", newProcError: testErr},
		"testCtx",
	)

	_, _, err := prov.NewProcessor(NewContext(nil))
	r.Error(err)

	r.Equal(
		errctx.AddContext(testErr, "testCtx"),
		err,
	)
}

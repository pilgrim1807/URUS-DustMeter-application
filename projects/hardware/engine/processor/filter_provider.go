package processor

import (
	"strings"

	"github.com/antonmedv/expr"
	"github.com/pkg/errors"

	"urus.city/projects/hardware/common/go/types/hashable"
	"urus.city/projects/hardware/engine/schema"
)

type filterProvider struct {
	predExprString string
}

// NewFilterProvider makes a Filter processor provider.
//
// The provided processor evaluates a predicate expression against its input
// data and, if the result is true, passes along all the input data as its
// output. Otherwise no data is returned.
//
// The expression execution environment contains the conventinal `time` and `ch`
// fields (see `ExprEnv`).
func NewFilterProvider(predExprString string) (Provider, error) {
	return &filterProvider{
		predExprString: predExprString,
	}, nil
}

// NewProcessor implements Provider.
func (pprov *filterProvider) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	ktx.Logger().Infof("new proc %v%v", strings.Repeat("-", ktx.Depth()), pprov.Name())

	predProg, chanRefs, err := CompileExpr(
		pprov.predExprString,
		ktx.ExprEnvClone(),
		expr.AsBool(),
	)
	if err != nil {
		return nil, nil, ktx.ContextualizeError(errors.Wrapf(err, "compile predicate expr"))
	}

	_, err = schema.Check(ktx.CurrentSchema(), schema.SameGroup(chanRefs...))
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	proc, err := newFilterProcessor(ktx, predProg, chanRefs)
	if err != nil {
		return nil, nil, ktx.ContextualizeError(err)
	}

	return proc, ktx.CurrentSchema(), nil
}

// HashableParams implements Provider.
func (pprov *filterProvider) HashableParams() hashable.Hashable {
	return hashable.Tagged("FilterProc", hashable.Map{
		"pred_expr": hashable.String(strings.TrimSpace(pprov.predExprString)),
	})
}

// Name implements Provider.
func (pprov *filterProvider) Name() string {
	return "filter"
}

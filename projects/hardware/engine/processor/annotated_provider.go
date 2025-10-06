package processor

import (
	"fmt"

	"urus.city/projects/hardware/common/go/errctx"
	"urus.city/projects/hardware/engine/schema"
)

type annotatedProvider[C any] struct {
	Provider

	name         string
	errorContext *C
}

var _ Provider = (*annotatedProvider[any])(nil)

// AddName creates annotated processor provider with only name added.
// See AddNameAndErrorContext().
func AddName(inner Provider, name string) Provider {
	return newAnnotatedProvider[struct{}](inner, name, nil)
}

// AddErrorContext creates annotated processor provider with only error context added.
// See AddNameAndErrorContext().
func AddErrorContext[C any](inner Provider, sctx C) Provider {
	return newAnnotatedProvider(inner, "", &sctx)
}

// AddNameAndErrorContext creates annotated processor provider with both name
// and error context added.
// The name is used to wrap inner provider's, which is useful when printing
// processor topology in logs.
// The error context is attached to errors returned by the inner provider's
// NewProcessorMethod(). Useful for storing and retrieving some external context
// when displaying schema check or other provider creation errors.
func AddNameAndErrorContext[C any](inner Provider, name string, sctx C) Provider {
	return newAnnotatedProvider(inner, name, &sctx)
}

func newAnnotatedProvider[C any](inner Provider, name string, sctx *C) *annotatedProvider[C] {
	return &annotatedProvider[C]{
		Provider: inner,

		name:         name,
		errorContext: sctx,
	}
}

func (pprov *annotatedProvider[C]) NewProcessor(ktx Context) (Processor, []schema.ChannelWithSyncGroups, error) {
	res, schm, err := pprov.Provider.NewProcessor(ktx)
	if err != nil {
		if pprov.errorContext != nil {
			return res, schm, errctx.AddContext(err, *pprov.errorContext)
		}

		return res, schm, err
	}
	return res, schm, nil
}

func (pprov *annotatedProvider[C]) Name() string {
	if pprov.name != "" {
		return fmt.Sprintf("%s(%s)", pprov.name, pprov.Provider.Name())
	}

	return pprov.Provider.Name()
}

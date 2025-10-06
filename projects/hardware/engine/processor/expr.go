package processor

import (
	"fmt"

	"github.com/antonmedv/expr"
	"github.com/antonmedv/expr/ast"
	"github.com/antonmedv/expr/file"
	"github.com/antonmedv/expr/vm"
	"github.com/pkg/errors"
	"github.com/samber/lo"

	"urus.city/projects/hardware/engine/schema"
)

// CompileExpr compiles the given expression and extracts channel data
// references from it (see `ChanRefsVisitor`).
func CompileExpr(
	expString string,
	env ExprEnv,
	compileOptions ...expr.Option,
) (*vm.Program, []schema.Channel, error) {
	v := NewChanRefsVisitor()

	opts := append(
		[]expr.Option{
			expr.Patch(v),
			expr.Env(env),
		},
		compileOptions...,
	)

	prog, err := expr.Compile(
		expString,
		opts...,
	)
	if err != nil {
		return nil, nil, errors.Wrapf(err, "compile")
	}

	if v.Error() != nil {
		return nil, nil, v.Error().Bind(prog.Source)
	}

	return prog, v.ChanRefsList(), nil
}

// ChanRefsVisitor finds channel data references in an expression AST.
//
// A channel data raference is a term which indexes the `ch` map. For example
//
//	ch['a'] + ch['b'] + 1
//
// contains references to channels `a` and `b`.
//
// The `ch` map can only be indexed with a string literal, otherwise an error
// will be returned.
type ChanRefsVisitor struct {
	lastIdent *string
	chanRefs  map[schema.Channel]bool
	err       *file.Error
}

// NewChanRefsVisitor ...
func NewChanRefsVisitor() *ChanRefsVisitor {
	return &ChanRefsVisitor{chanRefs: map[string]bool{}}
}

// Exit ...
func (v *ChanRefsVisitor) Exit(node *ast.Node) {
	// if we've already encountered an error, there's no point to continue
	if v.err != nil {
		return
	}

	switch nt := (*node).(type) {
	case *ast.IdentifierNode:
		// we store the last seen identifier
		v.lastIdent = &nt.Value

	case *ast.IndexNode:
		// when we stumble upon an index node (`[...]`)
		// we check if the last seen identified was `ch`
		// and if so, we then check if it's being indexed with a plain string
		// and not anything else

		if v.lastIdent != nil && *v.lastIdent == exprEnvChanDataField {
			if n, ok := nt.Index.(*ast.StringNode); ok {
				v.chanRefs[n.Value] = true
			} else {
				v.err = &file.Error{
					Message: fmt.Sprintf(
						"channels data can only be indexed with a string (got %T)",
						nt.Index,
					),
					Location: nt.Location(),
				}
			}
		}
	}
}

// Enter ...
func (v *ChanRefsVisitor) Enter(node *ast.Node) {
}

// Error returns an error encountered during the AST walk.
func (v *ChanRefsVisitor) Error() *file.Error {
	return v.err
}

// ChanRefsList returns found channel data references.
func (v *ChanRefsVisitor) ChanRefsList() []schema.Channel {
	return lo.Keys(v.chanRefs)
}

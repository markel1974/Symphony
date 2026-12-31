package compiler

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// Named results, as in Go: func f() (n int, err error) declares n and err as
// variables initialized to their zero value; a bare return returns them, and
// return a, b assigns them before returning. The function object records their
// slots (objects.Func.SetNamedResults) so that the VM returns their values after
// the deferred calls have run: a deferred closure may change them (the usual
// recover idiom sets err).

// defineNamedResults defines the named result variables of a function at their
// zero value, exactly as var n int; var err error would. Unnamed results: nil.
func (c *Functions) defineNamedResults(results *ast.FieldList) ([]*tables.Symbol, error) {
	if results == nil || len(results.List) == 0 || len(results.List[0].Names) == 0 {
		return nil, nil
	}
	var symbols []*tables.Symbol
	for _, field := range results.List {
		for _, name := range field.Names {
			id := name
			if id.Name == tables.UndefinedSymbol {
				// _ is unnamed in the body but still a result slot
				id = &ast.Ident{NamePos: name.NamePos, Name: "__named_result_" + strconv.Itoa(len(symbols))}
			}
			decl := &ast.DeclStmt{Decl: &ast.GenDecl{TokPos: name.NamePos, Tok: token.VAR, Specs: []ast.Spec{
				&ast.ValueSpec{Names: []*ast.Ident{id}, Type: field.Type},
			}}}
			if err := c.compile(decl); err != nil {
				return nil, err
			}
			symbol, ok := c.scopes.SymbolResolve(id.Name)
			if !ok {
				return nil, tables.NewCompilerError(c.fileSet, name, "named result %s not defined", id.Name)
			}
			symbols = append(symbols, symbol)
		}
	}
	return symbols, nil
}

// namedResultSlots encodes the local slots of the named results for the VM:
// -(idx+1) for a boxed variable (its slot holds the cell).
func namedResultSlots(symbols []*tables.Symbol) []int {
	if len(symbols) == 0 {
		return nil
	}
	slots := make([]int, len(symbols))
	for i, s := range symbols {
		slots[i] = s.Index()
		if s.Boxed() {
			slots[i] = -(s.Index() + 1)
		}
	}
	return slots
}

// namedReturn compiles a return in a function with named results: explicit values
// are first assigned to the result variables (by symbol: an inner variable with the
// same name must not catch them), then the variables are returned.
func (c *Functions) namedReturn(node *ast.ReturnStmt, named []*tables.Symbol) error {
	if len(node.Results) > 0 {
		for _, result := range node.Results {
			if err := c.compile(result); err != nil {
				return err
			}
			if err := emitValueCopy(c.scopes, node.Pos(), result); err != nil {
				return err
			}
		}
		// the last value is on top (one call yielding all the results included)
		for i := len(named) - 1; i >= 0; i-- {
			if err := c.scopes.SymbolEmitSetAndPop(node.Pos(), named[i]); err != nil {
				return err
			}
		}
	}
	return c.emitNamedReturn(node.Pos(), named)
}

// emitNamedReturn returns the current values of the named result variables.
func (c *Functions) emitNamedReturn(pos token.Pos, named []*tables.Symbol) error {
	for _, s := range named {
		if err := c.scopes.SymbolEmitGet(pos, s); err != nil {
			return err
		}
	}
	_, err := c.scopes.SymbolEmit(pos, native.OpReturnId, len(named))
	return err
}

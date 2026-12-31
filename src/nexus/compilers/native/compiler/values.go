package compiler

import (
	"go/ast"
	"go/token"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// Struct value semantics, as in Go: assigning a struct, passing it by value,
// returning it, storing it in a slice/map/field or sending it on a channel
// copies it. A struct is a reference object in the VM, so the compiler emits
// OpValueCopy (a no-op on anything but a struct) where Go copies and the value
// may be shared: when it is read from a variable, a field, an element or
// through a pointer. A fresh value (literal, call result) needs no copy.
// Struct parameters and receivers passed by value are copied by the callee on
// entry (copyStructParams), which covers every way of calling.

// primitiveTypes are the types whose variables can never hold a struct.
var primitiveTypes = map[string]bool{
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	"float32": true, "float64": true, "string": true, "bool": true, "byte": true, "rune": true,
}

// needsValueCopy reports whether expr reads a possibly shared value (a variable,
// a field, an element, a dereference) that might be a struct.
func needsValueCopy(scopes *tables.Scopes, expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return needsValueCopy(scopes, e.X)
	case *ast.Ident:
		switch e.Name {
		case "nil", "true", "false", tables.UndefinedSymbol:
			return false
		}
		if symbol, ok := scopes.SymbolResolve(e.Name); ok {
			if t, known := symbol.ReturnTypeFirst(); known && primitiveTypes[t] {
				return false
			}
		}
		return true
	case *ast.SelectorExpr, *ast.IndexExpr, *ast.StarExpr:
		return true
	}
	return false
}

// emitValueCopy emits OpValueCopy after the value of expr when it may be a shared struct.
func emitValueCopy(scopes *tables.Scopes, pos token.Pos, expr ast.Expr) error {
	if !needsValueCopy(scopes, expr) {
		return nil
	}
	_, err := scopes.SymbolEmit(pos, native.OpValueCopyId)
	return err
}

// isStructValueType reports whether a declared type is a struct passed by value (T, not *T).
func isStructValueType(defs *tables.DefinitionTable, t ast.Expr) bool {
	ident, ok := t.(*ast.Ident)
	if !ok {
		return false
	}
	_, isStruct := defs.StructGet(ident.Name)
	return isStruct && !defs.StructIsBuiltin(ident.Name)
}

// copyStructParams makes the callee own a copy of every struct or array ([N]T)
// parameter (or receiver) passed by value, so changes to it do not reach the caller.
func (c *Functions) copyStructParams(pos token.Pos, fields *ast.FieldList, symbols []*tables.Symbol) error {
	if fields == nil {
		return nil
	}
	byValue := map[string]bool{}
	for _, f := range fields.List {
		if _, isArray := isFixedArray(f.Type); isArray || isStructValueType(c.definitionTable, f.Type) {
			for _, n := range f.Names {
				byValue[n.Name] = true
			}
		}
	}
	if len(byValue) == 0 {
		return nil
	}
	for _, s := range symbols {
		if !byValue[s.Name()] {
			continue
		}
		if err := c.scopes.SymbolEmitGet(pos, s); err != nil {
			return err
		}
		if _, err := c.scopes.SymbolEmit(pos, native.OpValueCopyId); err != nil {
			return err
		}
		if err := c.scopes.SymbolEmitSetAndPop(pos, s); err != nil {
			return err
		}
	}
	return nil
}

// withElidedType gives an element literal of a slice, array or map literal its
// elided type, as Go does: []T{{...}} is []T{T{...}}, []*T{{...}} is []*T{&T{...}}.
func withElidedType(elt ast.Expr, elemType ast.Expr) ast.Expr {
	lit, ok := elt.(*ast.CompositeLit)
	if !ok || lit.Type != nil {
		return elt
	}
	typed := *lit
	if star, isPtr := elemType.(*ast.StarExpr); isPtr {
		typed.Type = star.X
		return &ast.UnaryExpr{OpPos: lit.Lbrace, Op: token.AND, X: &typed}
	}
	typed.Type = elemType
	return &typed
}

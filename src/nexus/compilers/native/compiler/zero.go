package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"

	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// Zero values and Go arrays.
//
// emitZero pushes the zero value of a type: 0, "", false for the basic types
// (and the named types based on them), a zeroed struct, an array ([N]T) of N
// zero values, nil for pointers, slices, maps, channels, functions and
// interfaces. Maps and slices made with make, and map literals, also get the
// zero value of their element type (OpZeroValue): a missing key yields it, as
// do the elements of make([]T, n).
//
// An array [N]T is a VM array marked fixed (OpArrayFix): a value, copied on
// assignment like a struct. N must be a constant expression.

// fileDecls holds the package-level constants, named types and functions of
// the files compiled so far: array lengths, zero values, constants used before
// their declaration, the order of initialization of the variables.
type fileDecls struct {
	consts map[string]constDecl
	types  map[string]ast.Expr
	funcs  map[string]*ast.FuncDecl
}

// constDecl is the declaration of a constant: its expression (repeated from
// the previous spec when omitted), its iota and type.
type constDecl struct {
	expr ast.Expr
	iota int
	typ  ast.Expr
}

// collectFileDecls records the package-level declarations of a file, and the
// named types declared at any level.
func (c *Declarations) collectFileDecls(file *ast.File) {
	if c.decls.consts == nil {
		c.decls = fileDecls{consts: map[string]constDecl{}, types: map[string]ast.Expr{}, funcs: map[string]*ast.FuncDecl{}}
	}
	for _, decl := range file.Decls {
		switch d := decl.(type) {
		case *ast.FuncDecl:
			if d.Recv == nil {
				c.decls.funcs[d.Name.Name] = d
			}
		case *ast.GenDecl:
			if d.Tok == token.CONST {
				forEachConst(d, func(name *ast.Ident, cd constDecl) {
					c.decls.consts[name.Name] = cd
				})
			}
		}
	}
	ast.Inspect(file, func(n ast.Node) bool {
		if s, ok := n.(*ast.TypeSpec); ok {
			c.decls.types[s.Name.Name] = s.Type
		}
		return true
	})
}

// constInt evaluates a constant integer expression: literals, declared
// constants and arithmetic on them (the length of an array, [N]T).
func (c *Declarations) constInt(expr ast.Expr) (int, error) {
	v, err := c.constEval(expr, 0, nil)
	if err != nil {
		return 0, err
	}
	n, ok := constant.Int64Val(constant.ToInt(v))
	if !ok || n < 0 {
		return 0, fmt.Errorf("invalid array length %s", v)
	}
	return int(n), nil
}

// isFixedArray reports whether t is an array type [N]T (not a slice).
func isFixedArray(t ast.Expr) (*ast.ArrayType, bool) {
	a, ok := t.(*ast.ArrayType)
	return a, ok && a.Len != nil
}

// underlying resolves a named non-struct type to its definition (type Celsius
// float64 is float64), following chains of names.
func (c *Declarations) underlying(t ast.Expr) ast.Expr {
	for i := 0; i < 16; i++ {
		ident, ok := t.(*ast.Ident)
		if !ok {
			return t
		}
		if sym, found := c.scopes.SymbolResolve(ident.Name); found && sym.IsStruct() {
			return t
		}
		def, found := c.decls.types[ident.Name]
		if !found {
			return t
		}
		t = def
	}
	return t
}

// structDef returns the struct type that t is defined as, following named
// types (type B A with type A struct{...}).
func (c *Declarations) structDef(t ast.Expr) (*ast.StructType, bool) {
	for i := 0; i < 16; i++ {
		id, isIdent := t.(*ast.Ident)
		if !isIdent || c.decls.types[id.Name] == nil {
			break
		}
		t = c.decls.types[id.Name]
	}
	st, ok := t.(*ast.StructType)
	return st, ok
}

// emitZero pushes the zero value of type t.
func (c *Declarations) emitZero(pos token.Pos, t ast.Expr) error {
	switch e := c.underlying(t).(type) {
	case *ast.ParenExpr:
		return c.emitZero(pos, e.X)
	case *ast.Ident:
		if sym, ok := c.scopes.SymbolResolve(e.Name); ok && sym.IsStruct() {
			return c.compileZeroStruct(pos, e.Name)
		}
		if typed, err := c.numericZero(pos, e.Name); typed || err != nil {
			return err // uint8(0), float32(0)
		}
		return c.emitEmbedded(pos, e.Name) // basic type, nil otherwise
	case *ast.ArrayType:
		if e.Len == nil {
			break // a nil slice
		}
		if _, isEllipsis := e.Len.(*ast.Ellipsis); isEllipsis {
			return fmt.Errorf("invalid use of [...] array outside a composite literal")
		}
		n, err := c.constInt(e.Len)
		if err != nil {
			return err
		}
		if _, err = c.scopes.SymbolEmit(pos, native.OpCreateArrayId, 0); err != nil {
			return err
		}
		return c.emitArrayFix(pos, e.Elt, n)
	}
	_, err := c.scopes.SymbolEmit(pos, native.OpNullId)
	return err
}

// emitArrayFix turns the array on top of the stack into an [n]elt array, the
// missing elements set to the zero value.
func (c *Declarations) emitArrayFix(pos token.Pos, elt ast.Expr, n int) error {
	if err := c.emitZero(pos, elt); err != nil {
		return err
	}
	_, err := c.scopes.SymbolEmit(pos, native.OpArrayFixId, n)
	return err
}

// hasValueZero reports whether a missing map element of type t needs a zero
// value other than nil: basic types, structs, arrays.
func (c *Declarations) hasValueZero(t ast.Expr) bool {
	switch e := c.underlying(t).(type) {
	case *ast.ParenExpr:
		return c.hasValueZero(e.X)
	case *ast.Ident:
		if sym, ok := c.scopes.SymbolResolve(e.Name); ok && sym.IsStruct() {
			return true
		}
		_, basic := c.initRef[e.Name]
		return basic
	case *ast.ArrayType:
		return e.Len != nil
	}
	return false
}

// emitElementZero gives the map or slice on top of the stack the zero value of
// its element type elt (OpZeroValue). For a slice (make([]T, n)) it is always
// set, nil included, so that no element is left unset.
func (c *Declarations) emitElementZero(pos token.Pos, elt ast.Expr, always bool) error {
	if !always && !c.hasValueZero(elt) {
		return nil
	}
	if err := c.emitZero(pos, elt); err != nil {
		return err
	}
	_, err := c.scopes.SymbolEmit(pos, native.OpZeroValueId)
	return err
}

// emitMakeZero completes make([]T, n) and make(map[K]V) with the zero value of
// the element type; the made value is on top of the stack.
func (c *Declarations) emitMakeZero(node *ast.CallExpr) error {
	if len(node.Args) == 0 {
		return nil
	}
	switch t := node.Args[0].(type) {
	case *ast.ArrayType:
		if t.Len == nil {
			return c.emitElementZero(node.Pos(), t.Elt, true)
		}
	case *ast.MapType:
		return c.emitElementZero(node.Pos(), t.Value, false)
	}
	return nil
}

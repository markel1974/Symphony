package compiler

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
)

// capturedNames returns the names a function body shares by reference:
// every identifier referenced inside a nested function literal (a closure
// sees the variable, not a copy) and every operand of the address operator.
//
// The analysis is by name and deliberately conservative: a name in the set
// only matters when the function defines a local with that name, and boxing
// a local that is not actually shared is correct (just an indirection
// more), while missing a shared one would give the closure a copy.
//
// ptrMethods are the methods with a pointer receiver of the named non-struct
// types: x.M() passes &x to them (a struct is passed as it is, being a reference).
func capturedNames(body *ast.BlockStmt, ptrMethods map[string]bool) map[string]bool {
	names := map[string]bool{}
	if body == nil {
		return names
	}
	ast.Inspect(body, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.UnaryExpr:
			if id, ok := t.X.(*ast.Ident); ok && t.Op == token.AND {
				names[id.Name] = true
			}
		case *ast.CallExpr:
			if sel, ok := t.Fun.(*ast.SelectorExpr); ok && ptrMethods[sel.Sel.Name] {
				if id, ok := sel.X.(*ast.Ident); ok {
					names[id.Name] = true
				}
			}
		case *ast.FuncLit:
			collectIdents(t.Body, names)
			return false
		}
		return true
	})
	return names
}

// collectIdents adds to names every identifier referenced in n, except the
// selected names of selector expressions (fields, methods, package members).
func collectIdents(n ast.Node, names map[string]bool) {
	ast.Inspect(n, func(n ast.Node) bool {
		switch t := n.(type) {
		case *ast.SelectorExpr:
			collectIdents(t.X, names)
			return false
		case *ast.Ident:
			names[t.Name] = true
		}
		return true
	})
}

// methodValue reports whether expr is a method value recv.Method (a method
// of a struct-typed variable used without calling it) and, if so, returns
// the expression implementing it (see methodValueLit). The result is a
// call, so callers that require call-free operands must hoist it.
func methodValue(scopes *tables.Scopes, defs *tables.DefinitionTable, expr ast.Expr) (ast.Expr, bool) {
	sel, ok := expr.(*ast.SelectorExpr)
	if !ok {
		return nil, false
	}
	structName, ok := exprStructName(scopes, defs, sel.X)
	if !ok {
		return nil, false
	}
	method, ok := scopes.SymbolResolve(tables.GetMangledName(structName, sel.Sel.Name))
	if !ok {
		return nil, false
	}
	return methodValueLit(sel.Pos(), sel.X, structName, sel.Sel.Name,
		len(method.InputNames()), len(method.ReturnTypes()) > 0), true
}

// methodValueLit builds the function literal implementing the method value
// recv.Method (bound to its receiver at evaluation time, as in Go):
//
//	func(r T) func(a0, ...) { return func(a0, ...) { [return] r.Method(a0, ...) } }(recv)
//
// nParams and hasResults come from the method declaration.
func methodValueLit(pos token.Pos, recv ast.Expr, structName, method string, nParams int, hasResults bool) ast.Expr {
	ident := func(name string) *ast.Ident { return &ast.Ident{NamePos: pos, Name: name} }
	const recvName = "__method_value_recv"
	params := &ast.FieldList{}
	var args []ast.Expr
	for i := 0; i < nParams; i++ {
		name := "__method_value_arg" + strconv.Itoa(i)
		params.List = append(params.List, &ast.Field{Names: []*ast.Ident{ident(name)}, Type: ident("any")})
		args = append(args, ident(name))
	}
	call := &ast.CallExpr{Fun: &ast.SelectorExpr{X: ident(recvName), Sel: ident(method)}, Args: args, Lparen: pos}
	var stmt ast.Stmt = &ast.ExprStmt{X: call}
	if hasResults {
		stmt = &ast.ReturnStmt{Return: pos, Results: []ast.Expr{call}}
	}
	bound := &ast.FuncLit{
		Type: &ast.FuncType{Func: pos, Params: params},
		Body: &ast.BlockStmt{Lbrace: pos, List: []ast.Stmt{stmt}},
	}
	binder := &ast.FuncLit{
		Type: &ast.FuncType{Func: pos, Params: &ast.FieldList{List: []*ast.Field{
			{Names: []*ast.Ident{ident(recvName)}, Type: ident(structName)},
		}}},
		Body: &ast.BlockStmt{Lbrace: pos, List: []ast.Stmt{&ast.ReturnStmt{Return: pos, Results: []ast.Expr{bound}}}},
	}
	return &ast.CallExpr{Fun: binder, Args: []ast.Expr{recv}, Lparen: pos}
}

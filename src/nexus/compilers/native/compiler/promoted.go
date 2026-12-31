package compiler

import (
	"go/ast"
	"go/token"
	"strconv"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
)

// Struct embedding, as in Go: the fields and methods of an embedded struct are
// promoted to the embedding one.
//
//   - Methods are promoted by synthesizing, before compilation, a forwarding
//     method on the embedding type (promotedMethodDecls), exactly what the Go
//     toolchain does: func (r *Der) Get() int { return r.Base.Get() }. Calls,
//     method values and interface satisfaction then need no special case.
//   - Fields are promoted at compile time by rewriting the selector to the
//     explicit path (promoteSelector): d.id becomes d.Base.id.

// promotedMethodDecls returns the forwarding methods for every method promoted
// through an embedded struct of a struct declared in decls. Go selector rules:
// the shallowest depth wins, a name found twice at the same depth is ambiguous
// (not promoted), and a method or field declared on the embedding type hides it.
func promotedMethodDecls(decls []ast.Decl) []ast.Decl {
	structs := map[string]*ast.StructType{}
	var order []string
	methods := map[string]map[string]*ast.FuncDecl{}
	for _, decl := range decls {
		switch d := decl.(type) {
		case *ast.GenDecl:
			if d.Tok != token.TYPE {
				continue
			}
			for _, spec := range d.Specs {
				ts, ok := spec.(*ast.TypeSpec)
				if !ok || ts.TypeParams != nil {
					continue
				}
				if st, ok := ts.Type.(*ast.StructType); ok {
					structs[ts.Name.Name] = st
					order = append(order, ts.Name.Name)
				}
			}
		case *ast.FuncDecl:
			if d.Recv == nil || len(d.Recv.List) != 1 {
				continue
			}
			recvType := d.Recv.List[0].Type
			if star, ok := recvType.(*ast.StarExpr); ok {
				recvType = star.X
			}
			ident, ok := recvType.(*ast.Ident)
			if !ok {
				continue
			}
			if methods[ident.Name] == nil {
				methods[ident.Name] = map[string]*ast.FuncDecl{}
			}
			methods[ident.Name][d.Name.Name] = d
		}
	}

	type promoted struct {
		path   []string
		method *ast.FuncDecl
	}
	var out []ast.Decl
	for _, name := range order {
		hidden := map[string]bool{}
		for m := range methods[name] {
			hidden[m] = true
		}
		for _, f := range structs[name].Fields.List {
			for _, n := range f.Names {
				hidden[n.Name] = true
			}
		}
		// Breadth-first over the embedding graph, one depth at a time.
		level := embeddedOf(structs, name, nil)
		visited := map[string]bool{name: true}
		found := map[string]*promoted{}
		var foundOrder []string
		for len(level) > 0 {
			atDepth := map[string]*promoted{}
			ambiguous := map[string]bool{}
			var depthOrder []string
			var next []embedded
			for _, e := range level {
				if visited[e.typeName] {
					continue
				}
				visited[e.typeName] = true
				for _, m := range sortedMethodNames(methods[e.typeName]) {
					if hidden[m] || found[m] != nil {
						continue
					}
					if atDepth[m] != nil {
						ambiguous[m] = true
						continue
					}
					atDepth[m] = &promoted{path: e.path, method: methods[e.typeName][m]}
					depthOrder = append(depthOrder, m)
				}
				next = append(next, embeddedOf(structs, e.typeName, e.path)...)
			}
			for _, m := range depthOrder {
				if ambiguous[m] {
					hidden[m] = true // ambiguous at this depth hides deeper ones too
					continue
				}
				found[m] = atDepth[m]
				foundOrder = append(foundOrder, m)
			}
			level = next
		}
		for _, m := range foundOrder {
			out = append(out, forwardingMethod(name, m, found[m].path, found[m].method))
		}
	}
	return out
}

// embedded is a struct reachable through a chain of embedded fields.
type embedded struct {
	typeName string
	path     []string
}

// embeddedOf lists the embedded struct fields (T or *T) of the struct typeName.
func embeddedOf(structs map[string]*ast.StructType, typeName string, path []string) []embedded {
	st, ok := structs[typeName]
	if !ok {
		return nil
	}
	var out []embedded
	for _, f := range st.Fields.List {
		if len(f.Names) != 0 {
			continue
		}
		t := f.Type
		if star, ok := t.(*ast.StarExpr); ok {
			t = star.X
		}
		ident, ok := t.(*ast.Ident)
		if !ok {
			continue
		}
		p := append(append([]string{}, path...), ident.Name)
		out = append(out, embedded{typeName: ident.Name, path: p})
	}
	return out
}

func sortedMethodNames(m map[string]*ast.FuncDecl) []string {
	names := make([]string, 0, len(m))
	for n := range m {
		names = append(names, n)
	}
	// insertion sort: few methods, keeps output deterministic
	for i := 1; i < len(names); i++ {
		for j := i; j > 0 && names[j] < names[j-1]; j-- {
			names[j], names[j-1] = names[j-1], names[j]
		}
	}
	return names
}

// forwardingMethod builds func (r *typeName) M(a0, ...) [results] { [return] r.<path>.M(a0, ...) }.
func forwardingMethod(typeName, method string, path []string, target *ast.FuncDecl) *ast.FuncDecl {
	pos := target.Pos()
	ident := func(name string) *ast.Ident { return &ast.Ident{NamePos: pos, Name: name} }
	const recvName = "__promoted_recv"

	params := &ast.FieldList{}
	var args []ast.Expr
	ellipsis := token.NoPos
	if target.Type.Params != nil {
		for _, f := range target.Type.Params.List {
			n := len(f.Names)
			if n == 0 {
				n = 1
			}
			field := &ast.Field{Type: f.Type}
			for i := 0; i < n; i++ {
				name := "__promoted_arg" + strconv.Itoa(len(args))
				field.Names = append(field.Names, ident(name))
				args = append(args, ident(name))
			}
			if _, ok := f.Type.(*ast.Ellipsis); ok {
				ellipsis = pos
			}
			params.List = append(params.List, field)
		}
	}

	var recv ast.Expr = ident(recvName)
	for _, p := range path {
		recv = &ast.SelectorExpr{X: recv, Sel: ident(p)}
	}
	call := &ast.CallExpr{Fun: &ast.SelectorExpr{X: recv, Sel: ident(method)}, Args: args, Lparen: pos, Ellipsis: ellipsis}
	var stmt ast.Stmt = &ast.ExprStmt{X: call}
	if target.Type.Results != nil && len(target.Type.Results.List) > 0 {
		stmt = &ast.ReturnStmt{Return: pos, Results: []ast.Expr{call}}
	}
	return &ast.FuncDecl{
		Recv: &ast.FieldList{List: []*ast.Field{{
			Names: []*ast.Ident{ident(recvName)},
			Type:  &ast.StarExpr{Star: pos, X: ident(typeName)},
		}}},
		Name: ident(method),
		Type: &ast.FuncType{Func: pos, Params: params, Results: target.Type.Results},
		Body: &ast.BlockStmt{Lbrace: pos, List: []ast.Stmt{stmt}},
	}
}

// exprStructName returns the struct type of a receiver expression: a variable
// of struct type, a (chain of) struct field(s) of one, or those through * or ().
func exprStructName(scopes *tables.Scopes, defs *tables.DefinitionTable, expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return exprStructName(scopes, defs, e.X)
	case *ast.StarExpr:
		return exprStructName(scopes, defs, e.X)
	case *ast.Ident:
		symbol, ok := scopes.SymbolResolve(e.Name)
		if !ok || !symbol.IsStruct() || symbol.IsInterface() {
			return "", false
		}
		return symbol.StructName(), true
	case *ast.SelectorExpr:
		base, ok := exprStructName(scopes, defs, e.X)
		if !ok {
			return "", false
		}
		field, ok := structField(defs, base, e.Sel.Name)
		if !ok {
			return "", false
		}
		if _, container, kind := field.Options(); container != "" || kind != "struct" {
			return "", false
		}
		if _, named := defs.NamedUnderlying(field.FieldBase()); named {
			return "", false // a named non-struct type (type L []int), not a struct
		}
		return field.FieldBase(), true
	}
	return "", false
}

// valueStructName returns the concrete struct type of a value expression: a
// struct literal T{...}, &T{...}, &x, or a receiver-like expression (see exprStructName).
func valueStructName(scopes *tables.Scopes, defs *tables.DefinitionTable, expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.UnaryExpr:
		if e.Op == token.AND {
			return valueStructName(scopes, defs, e.X)
		}
		return "", false
	case *ast.CompositeLit:
		if ident, ok := e.Type.(*ast.Ident); ok {
			if _, isStruct := defs.StructGet(ident.Name); isStruct {
				return ident.Name, true
			}
		}
		return "", false
	}
	return exprStructName(scopes, defs, expr)
}

// structField returns the field declared directly on the struct structName.
func structField(defs *tables.DefinitionTable, structName, fieldName string) (tables.IStructField, bool) {
	sd, ok := defs.StructGet(structName)
	if !ok {
		return nil, false
	}
	for _, f := range sd.Fields() {
		if f.FieldName() == fieldName {
			return f, true
		}
	}
	return nil, false
}

// isEmbeddedField reports whether a struct field is an embedded one (no name in the source).
func isEmbeddedField(f tables.IStructField) bool {
	field, ok := f.FieldNode().(*ast.Field)
	return ok && len(field.Names) == 0
}

// promoteSelector rewrites a selector on a promoted field to its explicit
// path through the embedded structs (d.id -> d.Base.id). Any other selector
// (direct field, method, package member, unknown receiver) is returned as is.
func promoteSelector(scopes *tables.Scopes, defs *tables.DefinitionTable, sel *ast.SelectorExpr) *ast.SelectorExpr {
	structName, ok := exprStructName(scopes, defs, sel.X)
	if !ok {
		return sel
	}
	name := sel.Sel.Name
	if _, direct := structField(defs, structName, name); direct {
		return sel
	}
	if _, isMethod := scopes.SymbolResolve(tables.GetMangledName(structName, name)); isMethod {
		return sel
	}
	// Breadth-first: the shallowest embedded struct declaring the field wins.
	type node struct {
		typeName string
		path     []string
	}
	level := []node{{typeName: structName}}
	visited := map[string]bool{}
	for len(level) > 0 {
		var next []node
		var hit []string
		hits := 0
		for _, n := range level {
			if visited[n.typeName] {
				continue
			}
			visited[n.typeName] = true
			sd, ok := defs.StructGet(n.typeName)
			if !ok {
				continue
			}
			for _, f := range sd.Fields() {
				if !isEmbeddedField(f) {
					continue
				}
				path := append(append([]string{}, n.path...), f.FieldName())
				if _, has := structField(defs, f.FieldBase(), name); has {
					hit = path
					hits++
				}
				next = append(next, node{typeName: f.FieldBase(), path: path})
			}
		}
		if hits == 1 {
			x := sel.X
			for _, p := range hit {
				x = &ast.SelectorExpr{X: x, Sel: &ast.Ident{NamePos: sel.Sel.NamePos, Name: p}}
			}
			return &ast.SelectorExpr{X: x, Sel: sel.Sel}
		}
		if hits > 1 {
			return sel // ambiguous selector: invalid Go, leave it to fail
		}
		level = next
	}
	return sel
}

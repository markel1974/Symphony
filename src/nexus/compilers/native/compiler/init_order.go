package compiler

import (
	"go/ast"
	"go/token"
)

// initOrder returns the package-level declarations in the order Go
// initializes them: the constants first, then the variables by dependency.
// A variable is initialized after the variables its initializer refers to,
// directly or through the functions it calls (var a = b + 1; var b = 2
// initializes b first); among the ready ones, the first declared goes first.
// Variables in a dependency cycle keep the order of declaration.
func (c *Declarations) initOrder(decls []ast.Decl) []ast.Decl {
	var out []ast.Decl
	type varSpec struct {
		spec  *ast.ValueSpec
		gen   *ast.GenDecl
		names []string
		deps  map[string]bool
	}
	var vars []*varSpec
	isVar := map[string]bool{}
	for _, decl := range decls {
		gen, ok := decl.(*ast.GenDecl)
		if !ok || gen.Tok != token.VAR {
			out = append(out, decl)
			continue
		}
		for _, spec := range gen.Specs {
			vs := spec.(*ast.ValueSpec)
			v := &varSpec{spec: vs, gen: gen}
			for _, name := range vs.Names {
				v.names = append(v.names, name.Name)
				isVar[name.Name] = true
			}
			vars = append(vars, v)
		}
	}
	funcRefs := map[string]map[string]bool{}
	for _, v := range vars {
		v.deps = map[string]bool{}
		for _, value := range v.spec.Values {
			c.collectRefs(value, v.deps, funcRefs, map[string]bool{})
		}
	}
	initialized := map[string]bool{}
	done := make([]bool, len(vars))
	for n := 0; n < len(vars); n++ {
		pick := -1
		for i, v := range vars {
			if done[i] {
				continue
			}
			if pick < 0 {
				pick = i // in a cycle: the first declared
			}
			ready := true
			for dep := range v.deps {
				if isVar[dep] && !initialized[dep] && !contains(v.names, dep) {
					ready = false
					break
				}
			}
			if ready {
				pick = i
				break
			}
		}
		done[pick] = true
		for _, name := range vars[pick].names {
			initialized[name] = true
		}
		g := vars[pick].gen
		out = append(out, &ast.GenDecl{Doc: g.Doc, TokPos: g.TokPos, Tok: token.VAR, Specs: []ast.Spec{vars[pick].spec}})
	}
	return out
}

// collectRefs adds to refs the names expr refers to, and those referred to by
// the bodies of the package functions it calls (funcRefs caches them).
func (c *Declarations) collectRefs(expr ast.Node, refs map[string]bool, funcRefs map[string]map[string]bool, visiting map[string]bool) {
	ast.Inspect(expr, func(n ast.Node) bool {
		switch e := n.(type) {
		case *ast.SelectorExpr:
			c.collectRefs(e.X, refs, funcRefs, visiting) // not the field or method name
			return false
		case *ast.Ident:
			refs[e.Name] = true
			fn, isFunc := c.decls.funcs[e.Name]
			if !isFunc || visiting[e.Name] {
				return true
			}
			body, cached := funcRefs[e.Name]
			if !cached {
				visiting[e.Name] = true
				body = map[string]bool{}
				if fn.Body != nil {
					c.collectRefs(fn.Body, body, funcRefs, visiting)
				}
				delete(visiting, e.Name)
				funcRefs[e.Name] = body
			}
			for name := range body {
				refs[name] = true
			}
		}
		return true
	})
}

func contains(names []string, name string) bool {
	for _, n := range names {
		if n == name {
			return true
		}
	}
	return false
}

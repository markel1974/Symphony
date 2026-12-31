package compiler

import (
	"go/ast"
	"go/token"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// Numeric types.
//
// The VM gives each integer its Go type and each float its size (see
// objects/numeric.go); the compiler sets them with OpConvert:
//
//   - explicit conversions, uint8(x), float64(i), Celsius(100);
//   - where Go converts an untyped constant to the type it is assigned to: a
//     var with a type, an assignment to a variable, field or element whose
//     type is known, the arguments of a function (converted on entry, against
//     its parameter types), the results of a return, the elements of a
//     composite literal and of append;
//   - the zero values of the sized types are constants of their type.
//
// The type of a variable is the one it was declared with or, for x := v, the
// type of v when it can be told at compile time (exprType); int needs no
// conversion, being the type of untyped integer constants.

// numericTarget returns the OpConvert target of type t: a basic numeric type
// or a named type based on one.
func (c *Declarations) numericTarget(t ast.Expr) (uint8, bool) {
	if t == nil {
		return 0, false
	}
	id, ok := c.underlying(t).(*ast.Ident)
	if !ok {
		return 0, false
	}
	target, ok := objects.NumericKinds[id.Name]
	return target, ok
}

// emitImplicitConvert converts the value on top of the stack to the type t,
// as Go does for an untyped constant assigned to a t. Nothing is emitted for
// int and the non-numeric types.
func (c *Declarations) emitImplicitConvert(pos token.Pos, t ast.Expr) error {
	target, ok := c.numericTarget(t)
	if !ok || target == uint8(objects.IntKindInt) {
		return nil
	}
	_, err := c.scopes.SymbolEmit(pos, native.OpConvertId, int(target))
	return err
}

// numericZero pushes the zero value of a sized numeric type (uint8, float32...)
// and reports false for the others, whose zero is the untyped one.
func (c *Declarations) numericZero(pos token.Pos, name string) (bool, error) {
	target, ok := objects.NumericKinds[name]
	if !ok || target == uint8(objects.IntKindInt) || target == objects.ConvertFloat64 {
		return false, nil
	}
	var zero objects.IObject
	if target == objects.ConvertFloat32 {
		zero = objects.NewFloatKind(c.gk, objects.FrameStatic, 0, true)
	} else {
		zero = objects.NewIntKind(c.gk, objects.FrameStatic, 0, objects.IntKind(target))
	}
	idx := c.constants.AddOrGet("$_zero_"+name, zero)
	_, err := c.scopes.SymbolEmit(pos, native.OpConstantId, idx)
	return true, err
}

// elemType returns the element type of a slice, array or map type (following
// named types), nil otherwise.
func (c *Declarations) elemType(t ast.Expr) ast.Expr {
	if t == nil {
		return nil
	}
	switch e := c.underlying(t).(type) {
	case *ast.ArrayType:
		return e.Elt
	case *ast.MapType:
		return e.Value
	case *ast.StarExpr: // a pointer to an array
		if a, ok := c.underlying(e.X).(*ast.ArrayType); ok {
			return a.Elt
		}
	}
	return nil
}

// fieldType returns the declared type of field name of struct structName.
func (c *Declarations) fieldType(structName string, name string) ast.Expr {
	field, ok := structField(c.definitionTable, structName, name)
	if !ok {
		return nil
	}
	if decl, ok := field.FieldNode().(*ast.Field); ok {
		return decl.Type
	}
	return nil
}

// exprType returns the type of expr when it can be told at compile time
// (best effort; nil when unknown or an untyped integer constant).
func (c *Declarations) exprType(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.BasicLit:
		if e.Kind == token.FLOAT {
			return &ast.Ident{NamePos: e.Pos(), Name: "float64"}
		}
	case *ast.ParenExpr:
		return c.exprType(e.X)
	case *ast.Ident:
		if sym, ok := c.scopes.SymbolResolve(e.Name); ok {
			return sym.DeclType()
		}
	case *ast.UnaryExpr:
		if e.Op == token.SUB || e.Op == token.ADD || e.Op == token.XOR {
			return c.exprType(e.X)
		}
	case *ast.BinaryExpr:
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return nil
		case token.SHL, token.SHR:
			return c.exprType(e.X)
		}
		if t := c.exprType(e.X); t != nil {
			return t
		}
		return c.exprType(e.Y)
	case *ast.CompositeLit:
		return e.Type
	case *ast.StarExpr:
		if p, ok := c.exprType(e.X).(*ast.StarExpr); ok {
			return p.X
		}
	case *ast.IndexExpr:
		return c.elemType(c.exprType(e.X))
	case *ast.SelectorExpr:
		if base, ok := exprStructName(c.scopes, c.definitionTable, e.X); ok {
			return c.fieldType(base, e.Sel.Name)
		}
	case *ast.CallExpr:
		id, ok := e.Fun.(*ast.Ident)
		if !ok {
			return nil
		}
		if _, shadowed := c.scopes.SymbolResolve(id.Name); !shadowed {
			if _, numeric := objects.NumericKinds[id.Name]; numeric && len(e.Args) == 1 {
				return id // uint8(x)
			}
			if id.Name == "make" && len(e.Args) > 0 {
				return e.Args[0]
			}
		}
		if _, named := c.definitionTable.NamedUnderlying(id.Name); named && len(e.Args) == 1 {
			return id // Celsius(100)
		}
		if fn, ok := c.decls.funcs[id.Name]; ok && fn.Type.Results != nil && len(fn.Type.Results.List) == 1 && len(fn.Type.Results.List[0].Names) <= 1 {
			if sym, found := c.scopes.SymbolResolve(id.Name); found && sym.Scope() == tables.GlobalScope {
				return fn.Type.Results.List[0].Type // the single result of a package function
			}
		}
	}
	return nil
}

// resultTypes lists the types of the results of a function, one per result.
func resultTypes(results *ast.FieldList) []ast.Expr {
	if results == nil {
		return nil
	}
	var out []ast.Expr
	for _, f := range results.List {
		n := len(f.Names)
		if n == 0 {
			n = 1
		}
		for i := 0; i < n; i++ {
			out = append(out, f.Type)
		}
	}
	return out
}

// convertParams converts the parameters of a sized numeric or float type on
// entry: f(3) with func f(x float64) receives 3, made 3.0 here.
func (c *Functions) convertParams(pos token.Pos, symbols []*tables.Symbol) error {
	for _, s := range symbols {
		target, ok := c.declarations.numericTarget(s.DeclType())
		if !ok || target == uint8(objects.IntKindInt) {
			continue
		}
		if err := c.scopes.SymbolEmitGet(pos, s); err != nil {
			return err
		}
		if _, err := c.scopes.SymbolEmit(pos, native.OpConvertId, int(target)); err != nil {
			return err
		}
		if err := c.scopes.SymbolEmitSetAndPop(pos, s); err != nil {
			return err
		}
	}
	return nil
}

// numericConversion compiles an explicit conversion to a basic numeric type,
// T(x); it reports false for any other call.
func (c *Functions) numericConversion(node *ast.CallExpr) (bool, error) {
	id, ok := node.Fun.(*ast.Ident)
	if !ok || len(node.Args) != 1 || node.Ellipsis.IsValid() {
		return false, nil
	}
	target, numeric := objects.NumericKinds[id.Name]
	if !numeric {
		return false, nil
	}
	if _, shadowed := c.scopes.SymbolResolve(id.Name); shadowed {
		return false, nil
	}
	if err := c.compile(node.Args[0]); err != nil {
		return true, err
	}
	_, err := c.scopes.SymbolEmit(node.Pos(), native.OpConvertId, int(target))
	return true, err
}

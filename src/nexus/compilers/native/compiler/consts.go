package compiler

import (
	"fmt"
	"go/ast"
	"go/constant"
	"go/token"
	"strconv"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
)

// Constants.
//
// A constant declaration is evaluated at compile time, as in Go: iota, the
// implicit repetition of the previous expression (and type) in a group,
// arithmetic, comparisons, shifts, conversions (Color(2), float64(1)) and
// len of a constant string. Each constant is then compiled as a variable
// initialized with the literal of its value, and the value is kept on its
// symbol, for the constants and array lengths that use it. An expression
// that cannot be evaluated here (math.Pi) is compiled as it is.

// forEachConst calls fn for each constant of a const declaration, with its
// expression (repeated from the previous spec when omitted), iota and type.
func forEachConst(gen *ast.GenDecl, fn func(name *ast.Ident, cd constDecl)) {
	var lastType ast.Expr
	var lastValues []ast.Expr
	for iota, spec := range gen.Specs {
		vs, ok := spec.(*ast.ValueSpec)
		if !ok {
			continue
		}
		typ, values := vs.Type, vs.Values
		if len(values) == 0 {
			typ, values = lastType, lastValues
		} else {
			lastType, lastValues = typ, values
		}
		for i, name := range vs.Names {
			var expr ast.Expr
			if i < len(values) {
				expr = values[i]
			}
			fn(name, constDecl{expr: expr, iota: iota, typ: typ})
		}
	}
}

// compileConstDecl compiles a const declaration (see the comment above).
func (c *Declarations) compileConstDecl(gen *ast.GenDecl) error {
	var err error
	forEachConst(gen, func(name *ast.Ident, cd constDecl) {
		if err != nil {
			return
		}
		if cd.expr == nil {
			err = tables.NewCompilerError(c.fileSet, name, "missing init expr for const declaration")
			return
		}
		typ := cd.typ
		if typ == nil {
			typ = c.constType(cd.expr) // Color(2), Red + 1: the type of the constant they give
		}
		value, evalErr := c.constEval(cd.expr, cd.iota, typ)
		init := cd.expr
		if evalErr == nil {
			init = constLiteral(name.Pos(), value)
		}
		if err = c.ValueSpec(&ast.ValueSpec{Names: []*ast.Ident{name}, Type: typ, Values: []ast.Expr{init}}); err != nil {
			return
		}
		if evalErr == nil && name.Name != "_" {
			if sym, ok := c.scopes.SymbolResolve(name.Name); ok {
				sym.SetConstValue(value)
			}
		}
	})
	return err
}

// constType returns the named type of a constant expression without a declared
// type: the conversion Color(2), or a typed constant it uses (Red + 1).
func (c *Declarations) constType(expr ast.Expr) ast.Expr {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return c.constType(e.X)
	case *ast.CallExpr:
		if id, ok := e.Fun.(*ast.Ident); ok && len(e.Args) == 1 {
			if _, named := c.definitionTable.NamedUnderlying(id.Name); named {
				return id
			}
		}
	case *ast.Ident:
		if sym, ok := c.scopes.SymbolResolve(e.Name); ok && sym.ConstValue() != nil && sym.NamedType() != "" {
			return &ast.Ident{NamePos: e.Pos(), Name: sym.NamedType()}
		}
	case *ast.UnaryExpr:
		return c.constType(e.X)
	case *ast.BinaryExpr:
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return nil // a comparison is an untyped boolean
		case token.SHL, token.SHR:
			return c.constType(e.X)
		}
		if t := c.constType(e.X); t != nil {
			return t
		}
		return c.constType(e.Y)
	}
	return nil
}

// constEval evaluates a constant expression with the given iota; typ is the
// type of the constant (nil when untyped), which converts the result.
func (c *Declarations) constEval(expr ast.Expr, iota int, typ ast.Expr) (v constant.Value, err error) {
	defer func() {
		if r := recover(); r != nil { // go/constant panics on invalid operations
			v, err = nil, fmt.Errorf("invalid constant expression: %v", r)
		}
	}()
	v, err = c.constValue(expr, iota, 0)
	if err != nil {
		return nil, err
	}
	if typ != nil {
		return c.constConvert(v, typ)
	}
	return v, nil
}

func (c *Declarations) constValue(expr ast.Expr, iota int, depth int) (constant.Value, error) {
	if depth > 64 {
		return nil, fmt.Errorf("constant expression too deep")
	}
	switch e := expr.(type) {
	case *ast.BasicLit:
		v := constant.MakeFromLiteral(e.Value, e.Kind, 0)
		if v.Kind() == constant.Unknown {
			return nil, fmt.Errorf("invalid literal %s", e.Value)
		}
		return v, nil
	case *ast.ParenExpr:
		return c.constValue(e.X, iota, depth+1)
	case *ast.Ident:
		if sym, ok := c.scopes.SymbolResolve(e.Name); ok {
			if v := sym.ConstValue(); v != nil {
				return v, nil
			}
			return nil, fmt.Errorf("%s is not a constant", e.Name)
		}
		switch e.Name {
		case "iota":
			return constant.MakeInt64(int64(iota)), nil
		case "true", "false":
			return constant.MakeBool(e.Name == "true"), nil
		}
		if cd, ok := c.decls.consts[e.Name]; ok && cd.expr != nil {
			// a package constant declared later in the file
			v, err := c.constValue(cd.expr, cd.iota, depth+1)
			if err != nil || cd.typ == nil {
				return v, err
			}
			return c.constConvert(v, cd.typ)
		}
		return nil, fmt.Errorf("%s is not a constant", e.Name)
	case *ast.UnaryExpr:
		x, err := c.constValue(e.X, iota, depth+1)
		if err != nil {
			return nil, err
		}
		return constant.UnaryOp(e.Op, x, 0), nil
	case *ast.BinaryExpr:
		x, err := c.constValue(e.X, iota, depth+1)
		if err != nil {
			return nil, err
		}
		y, err := c.constValue(e.Y, iota, depth+1)
		if err != nil {
			return nil, err
		}
		switch e.Op {
		case token.SHL, token.SHR:
			s, ok := constant.Uint64Val(constant.ToInt(y))
			if !ok {
				return nil, fmt.Errorf("invalid shift count %s", y)
			}
			return constant.Shift(constant.ToInt(x), e.Op, uint(s)), nil
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ:
			return constant.MakeBool(constant.Compare(x, e.Op, y)), nil
		case token.QUO:
			if x.Kind() == constant.Int && y.Kind() == constant.Int {
				return constant.BinaryOp(x, token.QUO_ASSIGN, y), nil // integer division
			}
		}
		return constant.BinaryOp(x, e.Op, y), nil
	case *ast.CallExpr:
		id, ok := e.Fun.(*ast.Ident)
		if !ok || len(e.Args) != 1 {
			break
		}
		x, err := c.constValue(e.Args[0], iota, depth+1)
		if err != nil {
			return nil, err
		}
		if id.Name == "len" {
			if _, shadowed := c.scopes.SymbolResolve("len"); !shadowed && x.Kind() == constant.String {
				return constant.MakeInt64(int64(len(constant.StringVal(x)))), nil
			}
			break
		}
		return c.constConvert(x, id) // a conversion: float64(1), Color(2)
	}
	return nil, fmt.Errorf("not a constant expression")
}

// constConvert converts a constant to the type typ (a basic type or a named
// type based on one).
func (c *Declarations) constConvert(v constant.Value, typ ast.Expr) (constant.Value, error) {
	id, ok := c.underlying(typ).(*ast.Ident)
	if !ok {
		return nil, fmt.Errorf("invalid constant type")
	}
	switch id.Name {
	case "float32":
		f, _ := constant.Float32Val(constant.ToFloat(v))
		return constant.MakeFloat64(float64(f)), nil
	case "float64":
		if f := constant.ToFloat(v); f.Kind() == constant.Float || f.Kind() == constant.Int {
			return f, nil
		}
	case "int", "int8", "int16", "int32", "int64", "uint", "uint8", "uint16", "uint32", "uint64", "uintptr", "byte", "rune":
		i := constant.ToInt(v)
		if i.Kind() != constant.Int {
			return nil, fmt.Errorf("constant %s truncated to integer", v)
		}
		if bits := unsignedBits[id.Name]; bits > 0 && constant.Sign(i) < 0 {
			// ^uint8(0): the complement is taken on the bits of the type
			mod := constant.Shift(constant.MakeInt64(1), token.SHL, bits)
			i = constant.BinaryOp(constant.BinaryOp(constant.BinaryOp(i, token.REM, mod), token.ADD, mod), token.REM, mod)
		}
		return i, nil
	case "string":
		if v.Kind() == constant.Int { // string(rune)
			r, _ := constant.Int64Val(v)
			return constant.MakeString(string(rune(r))), nil
		}
		if v.Kind() == constant.String {
			return v, nil
		}
	case "bool":
		if v.Kind() == constant.Bool {
			return v, nil
		}
	}
	return nil, fmt.Errorf("cannot convert %s to %s", v, id.Name)
}

// unsignedBits are the sizes of the unsigned integer types.
var unsignedBits = map[string]uint{"uint": 64, "uint8": 8, "byte": 8, "uint16": 16, "uint32": 32, "uint64": 64, "uintptr": 64}

// constLiteral returns the literal of a constant value.
func constLiteral(pos token.Pos, v constant.Value) ast.Expr {
	switch v.Kind() {
	case constant.Bool:
		return &ast.Ident{NamePos: pos, Name: strconv.FormatBool(constant.BoolVal(v))}
	case constant.String:
		return &ast.BasicLit{ValuePos: pos, Kind: token.STRING, Value: strconv.Quote(constant.StringVal(v))}
	case constant.Int:
		if i, ok := constant.Int64Val(v); ok {
			return &ast.BasicLit{ValuePos: pos, Kind: token.INT, Value: strconv.FormatInt(i, 10)}
		}
		u, _ := constant.Uint64Val(v) // above MaxInt64: the bits of an int64, as the VM holds it
		return &ast.BasicLit{ValuePos: pos, Kind: token.INT, Value: strconv.FormatInt(int64(u), 10)}
	}
	f, _ := constant.Float64Val(constant.ToFloat(v))
	return &ast.BasicLit{ValuePos: pos, Kind: token.FLOAT, Value: strconv.FormatFloat(f, 'g', -1, 64)}
}

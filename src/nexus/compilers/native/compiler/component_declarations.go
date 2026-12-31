package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// Declarations is a structure that manages compilation-related components such as scopes, constants, and imports.
type Declarations struct {
	gk              objects.IGateKeeper
	references      *tables.Constants
	constants       *tables.Constants
	scopes          *tables.Scopes
	fileSet         *token.FileSet
	imports         *Imports
	definitionTable *tables.DefinitionTable
	functionTables  *tables.FunctionTable
	initRef         map[string]int
	compile         func(node ast.Node) error
	decls           fileDecls // constants and named types, see zero.go
}

// NewDeclarations creates and returns a new instance of Declarations with the provided gatekeeper, tables, and imports.
func NewDeclarations(gk objects.IGateKeeper, references *tables.Constants, constants *tables.Constants, scopes *tables.Scopes, imports *Imports, definitionTable *tables.DefinitionTable, functionTables *tables.FunctionTable) *Declarations {
	return &Declarations{
		gk: gk, references: references, constants: constants, scopes: scopes,
		compile:         nil,
		definitionTable: definitionTable,
		functionTables:  functionTables,
		imports:         imports,
	}
}

// Setup initializes the Declarations object with a FileSet and a compile function, and sets up default constants for basic types.
func (c *Declarations) Setup(fileSet *token.FileSet, compile func(node ast.Node) error) error {
	c.fileSet = fileSet
	c.compile = compile
	boolConst := c.constants.AddOrGet("$_default_bool", c.gk.NewBool(objects.FrameStatic, false))
	intConst := c.constants.AddOrGet("$_default_int", c.gk.NewInt(objects.FrameStatic, 0))
	floatConst := c.constants.AddOrGet("$_default_float", c.gk.NewFloat(objects.FrameStatic, 0.0))
	charConst := c.constants.AddOrGet("$_default_char", c.gk.NewChar(objects.FrameStatic, 0))
	stringConst := c.constants.AddOrGet("$_default_string", c.gk.NewString(objects.FrameStatic, ""))
	c.initRef = map[string]int{
		"bool": boolConst,
		"int":  intConst, "int8": intConst, "int16": intConst, "int32": intConst, "int64": intConst,
		"uint": intConst, "uint8": intConst, "uint16": intConst, "uint32": intConst, "uint64": intConst,
		"uintptr": intConst, "byte": intConst,
		"float": floatConst, "float32": floatConst, "float64": floatConst,
		"char": charConst, "rune": charConst,
		"string": stringConst,
	}
	return nil
}

// Prepare initializes necessary resources or state within the Declarations instance for further operations.
func (c *Declarations) Prepare() error {
	return nil
}

// Compile finalizes the definition table, ensuring all definitions are resolved and ready for use.
func (c *Declarations) Compile() error {
	if err := c.definitionTable.Finalize(); err != nil {
		return err
	}
	return nil
}

// Finalize completes the initialization of Declarations and performs any final setup or cleanup required.
func (c *Declarations) Finalize() error {
	//if err := c.definitionTable.Finalize(); err != nil {
	//	return err
	//}
	return nil
}

// DeclStmt processes an `ast.DeclStmt` node by compiling its declaration and returns an error if the compilation fails.
func (c *Declarations) DeclStmt(node *ast.DeclStmt) error {
	if err := c.compile(node.Decl); err != nil {
		return err
	}
	return nil
}

// GenDecl processes a generic declaration node from the AST, compiling each specification within the declaration.
func (c *Declarations) GenDecl(node *ast.GenDecl) error {
	if node.Tok == token.CONST {
		return c.compileConstDecl(node)
	}
	for _, spec := range node.Specs {
		if err := c.compile(spec); err != nil {
			return err
		}
	}
	return nil
}

// TypeSpec processes a type specification node, registers types, and adds relevant fields for structs and interfaces.
func (c *Declarations) TypeSpec(node *ast.TypeSpec) error {
	typeName := node.Name.Name
	if _, ok := c.scopes.SymbolResolve(typeName); ok {
		return tables.NewCompilerError(c.fileSet, node, "type '%s' already defined", typeName)
	}

	switch t := node.Type.(type) {
	case *ast.StructType:
		c.definitionTable.StructAdd(typeName)
		// Access the generic type parameters on the struct definition so the
		// type table can resolve type-param references (e.g. items []T) later.
		if node.TypeParams != nil {
			tParamNames := make([]string, 0, len(node.TypeParams.List))
			for _, tp := range node.TypeParams.List {
				for _, name := range tp.Names {
					tParamNames = append(tParamNames, name.Name)
				}
			}
			if len(tParamNames) > 0 {
				c.definitionTable.StructSetTypeParams(typeName, tParamNames)
			}
		}
		if t.Fields != nil {
			for _, field := range t.Fields.List {
				// NAME RESOLUTION (Deep Search)
				var baseStructName string
				if _, isFunc := field.Type.(*ast.FuncType); isFunc {
					baseStructName = tables.FuncDefinition
				} else if ident := tables.GetIdent(field.Type); ident != nil {
					baseStructName = ident.Name
				} else {
					return fmt.Errorf("unsupported type: %v", field.Type)
				}

				// REGISTRATION
				if len(field.Names) == 0 {
					// Embedding (uses the base struct name as field name)
					c.definitionTable.StructAddField(typeName, baseStructName, baseStructName, field, field.Type)
				} else {
					// Normal fields
					for _, name := range field.Names {
						c.definitionTable.StructAddField(typeName, name.Name, baseStructName, field, field.Type)
					}
				}

				//var base string
				//if ident := tables.GetIdent(field.Type); ident != nil {
				//	base = ident.Name
				//}
				//for _, name := range field.Names {
				//	c.definitionTable.StructAddField(typeName, name.Name, base, field)
				//}
			}
		}
		symbol, err := c.scopes.SymbolDefineType(typeName)
		if err != nil {
			return err
		}
		symbol.SetStruct(typeName, nil)
	case *ast.InterfaceType:
		if err := c.definitionTable.InterfaceAdd(typeName, t); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		symbol, err := c.scopes.SymbolDefineType(typeName)
		if err != nil {
			return err
		}
		symbol.SetInterface(typeName)
		symbol.SetObject(c.gk.NewString(objects.FrameStatic, "interface:"+symbol.Name()))
	default:
		if node.Assign.IsValid() {
			return nil // an alias (type A = int) is the type it names
		}
		if st, isStruct := c.structDef(node.Type); isStruct {
			// type B A with A a struct: a struct with the fields of A (not its methods)
			return c.TypeSpec(&ast.TypeSpec{Name: node.Name, TypeParams: node.TypeParams, Type: st})
		}
		// a named non-struct type (type Color int, type L []int): it can have
		// methods; its values are those of the underlying type
		c.definitionTable.NamedAdd(typeName, node.Type)
		symbol, err := c.scopes.SymbolDefineType(typeName)
		if err != nil {
			return err
		}
		symbol.SetNamedType(typeName)
	}
	return nil
}

// ValueSpec processes an ast.ValueSpec node representing variable declarations, initializing declared variables as needed.
// It supports both initialized declarations (with values) and uninitialized declarations (with types or inferred types).
func (c *Declarations) ValueSpec(node *ast.ValueSpec) error {
	// var a, b = f() / var v, ok = m[k] / var t, ok = x.(T): one value for several
	// names, compiled as the equivalent a, b := ...
	if len(node.Values) == 1 && len(node.Names) > 1 {
		lhs := make([]ast.Expr, len(node.Names))
		for i, name := range node.Names {
			lhs[i] = name
		}
		return c.AssignStmt(&ast.AssignStmt{Lhs: lhs, TokPos: node.Pos(), Tok: token.DEFINE, Rhs: node.Values})
	}
	// CASE 1: Declaration has an initialization value (e.g. var x = 10)
	if len(node.Values) > 0 {
		for i, name := range node.Names {
			if i > len(node.Values)-1 {
				return tables.NewCompilerError(c.fileSet, node, "too few values for %s", name.Name)
			}
			if err := c.compile(node.Values[i]); err != nil {
				return err
			}
			if err := emitValueCopy(c.scopes, node.Pos(), node.Values[i]); err != nil {
				return err
			}
			if node.Type != nil { // var f float64 = 1: the value takes the type
				if err := c.emitImplicitConvert(node.Pos(), node.Type); err != nil {
					return err
				}
			}
			symbol, err := c.scopes.SymbolDefine(name.Name)
			if err != nil {
				return err
			}
			if node.Type != nil {
				symbol.SetDeclType(node.Type)
			} else {
				symbol.SetDeclType(c.exprType(node.Values[i]))
			}

			var definedSymbol *tables.Symbol
			if node.Type != nil {
				if typeIdent := tables.GetIdent(node.Type); typeIdent != nil {
					typeSymbol, ok := c.scopes.SymbolResolve(typeIdent.Name)
					if ok {
						definedSymbol = typeSymbol
						if definedSymbol.IsInterface() {
							symbol.SetInterface(typeIdent.Name) // Pass the type name (e.g. "Printer")
							symbol.SetObject(c.gk.NewString(objects.FrameStatic, "interface:"+symbol.Name()))
						}
					}
				}
			}

			if definedSymbol == nil {
				if rhsIdent := tables.GetIdent(node.Values[i]); rhsIdent != nil {
					if ass, ok := c.scopes.SymbolResolve(rhsIdent.Name); ok {
						definedSymbol = ass
					}
				} else if compLit, ok := node.Values[i].(*ast.CompositeLit); ok {
					if ident := tables.GetIdent(compLit.Type); ident != nil {
						if ass, ok := c.scopes.SymbolResolve(ident.Name); ok {
							definedSymbol = ass
						}
					}
				}
			}

			if definedSymbol != nil && definedSymbol.IsStruct() {
				c.definitionTable.TypeAssign(symbol, definedSymbol.StructName())
			} else if typeIdent, isIdent := node.Type.(*ast.Ident); isIdent && definedSymbol != nil && definedSymbol.NamedType() == typeIdent.Name {
				c.definitionTable.TypeAssign(symbol, typeIdent.Name) // var c Color = 2
			} else if definedSymbol != nil && definedSymbol.IsInterface() {
				inferredTypeName, _ := c.definitionTable.TypeInference(node.Values[i])
				if len(inferredTypeName) == 0 {
					return tables.NewCompilerError(c.fileSet, node, fmt.Sprintf("can't infer struct: %s", node.Values[i]))
				}
				structSymbol, ok := c.scopes.SymbolResolve(inferredTypeName)
				if !ok {
					return tables.NewCompilerError(c.fileSet, node, fmt.Sprintf("can't resolve struct: %s", inferredTypeName))
				}
				if err = c.handleInterfaceAssign(node.Pos(), symbol, structSymbol); err != nil {
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
			} else if inferredTypeName, _ := c.definitionTable.TypeInference(node.Values[i]); len(inferredTypeName) > 0 {
				c.definitionTable.TypeAssign(symbol, inferredTypeName)
			} else {
				symbol.SetObject(c.gk.NewString(objects.FrameStatic, symbol.Name()))
			}
			if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), symbol); err != nil {
				return err
			}
		}
		return nil
	}

	// CASE 2: Declaration has NO value (e.g. var p1 Printer)
	for _, name := range node.Names {
		symbol, err := c.scopes.SymbolDefine(name.Name)
		if err != nil {
			return err
		}
		symbol.SetDeclType(node.Type)
		if node.Type == nil {
			if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpNullId); err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), symbol); err != nil {
				return err
			}
			continue
		}

		// Check if the node type is a selector expression and extract its data
		if selName, selId, ok := tables.GetSelectorData(node.Type); ok {
			if ok = c.imports.EmitPackage(node.Pos(), selName, selId); ok {
				if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), symbol); err != nil {
					return err
				}
				continue
			}
		}

		isStructType := false
		if typeIdent := tables.GetIdent(node.Type); typeIdent != nil {
			if typeSymbol, ok := c.scopes.SymbolResolve(typeIdent.Name); ok {
				if typeSymbol.IsInterface() {
					c.definitionTable.InterfaceAssign(symbol, typeIdent.Name)
				} else if typeSymbol.IsStruct() {
					// only T itself has a zero struct: *T, []T, [N]T, map[K]T do not
					_, isStructType = node.Type.(*ast.Ident)
					c.definitionTable.TypeAssign(symbol, typeIdent.Name)
				}
			}
		}

		// SymbolEmit zero value for the type. For interfaces, pointers, slices and maps, the zero value is 'nil'.
		// For structs, emit a fully-initialized zero struct so that field assignments
		// (e.g. s.items = ...) work on the receiver inside methods.
		if isStructType {
			if typeIdent := tables.GetIdent(node.Type); typeIdent != nil {
				if err = c.compileZeroStruct(node.Pos(), typeIdent.Name); err != nil {
					return err
				}
			}
		} else if typeIdent, isIdent := node.Type.(*ast.Ident); isIdent && !symbol.IsInterface() {
			// basic type (or a named type based on one): its zero value (0, "", false)
			if err = c.emitZero(node.Pos(), typeIdent); err != nil {
				return err
			}
			c.definitionTable.TypeAssign(symbol, typeIdent.Name)
		} else if _, fixed := isFixedArray(node.Type); fixed {
			// [N]T: N zero values
			if err = c.emitZero(node.Pos(), node.Type); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		} else {
			if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpNullId); err != nil {
				return err
			}
		}
		if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), symbol); err != nil {
			return err
		}
	}
	return nil
}

// BasicLit processes an *ast.BasicLit node and converts it into a corresponding constant object based on its type.
func (c *Declarations) BasicLit(node *ast.BasicLit) error {
	var obj objects.IObject
	switch node.Kind {
	case token.INT:
		val, _ := strconv.ParseInt(node.Value, 0, 64)
		obj = c.gk.NewInt(objects.FrameStatic, val)
	case token.FLOAT:
		val, _ := strconv.ParseFloat(node.Value, 64)
		obj = c.gk.NewFloat(objects.FrameStatic, val)
	case token.CHAR:
		unquoted, err := strconv.Unquote(node.Value)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, "malformed character literal %s: %v", node.Value, err)
		}
		runes := []rune(unquoted)
		if len(runes) != 1 {
			return tables.NewCompilerError(c.fileSet, node, "character literal %s must contain exactly one character", node.Value)
		}
		obj = c.gk.NewChar(objects.FrameStatic, runes[0])
	case token.STRING:
		val, err := strconv.Unquote(node.Value)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, "malformed string literal %s: %v", node.Value, err)
		}
		obj = c.gk.NewString(objects.FrameStatic, val)
	default:
		return tables.NewCompilerError(c.fileSet, node, "unhandled literal: %s", node.Kind)
	}
	id := c.constants.Add("", obj)
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, id); err != nil {
		return err
	}
	return nil
}

// Ident processes an identifier node, handling special cases like "true", "false", "nil", and performing symbol resolution.
func (c *Declarations) Ident(node *ast.Ident) error {
	switch node.Name {
	case "true":
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpTrueId); err != nil {
			return err
		}
		return nil
	case "false":
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpFalseId); err != nil {
			return err
		}
		return nil
	case "nil":
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpNullId); err != nil {
			return err
		}
		return nil
	}
	symbol, ok := c.scopes.SymbolResolve(node.Name)
	if !ok {
		// If we can't resolve the symbol, we DON'T generate an error.
		// We assume it's a field name (e.g. 'Title' in 's.Title')
		// and that its parent node (*ast.SelectorExpr) has already handled it.
		// Simply, we don't emit any bytecode for this node.
		return nil
		//return NewCompilerError(c.FileSet, node,"[Ident] undefined variable: %s", node.Name)
	}
	if err := c.scopes.SymbolEmitGet(node.Pos(), symbol); err != nil {
		return err
	}
	return nil
}

// declaredResultTypes returns the result types of a call to a function declared at
// package level and called by name (f(...), or Max[int](...)), nil otherwise. A
// variable's ReturnTypes hold its own type, not the results of calling it.
func (c *Declarations) declaredResultTypes(call *ast.CallExpr) []string {
	fun := call.Fun
	for {
		paren, ok := fun.(*ast.ParenExpr)
		if !ok {
			break
		}
		fun = paren.X
	}
	switch t := fun.(type) {
	case *ast.IndexExpr:
		fun = t.X
	case *ast.IndexListExpr:
		fun = t.X
	}
	ident, ok := fun.(*ast.Ident)
	if !ok {
		return nil
	}
	symbol, ok := c.scopes.SymbolResolve(ident.Name)
	if !ok || symbol.Scope() != tables.GlobalScope || c.functionTables.GetByName(ident.Name) == nil {
		return nil
	}
	return symbol.ReturnTypes()
}

// AssignStmt processes an assignment statement, validating and compiling both the left-hand and right-hand sides.
func (c *Declarations) AssignStmt(node *ast.AssignStmt) error {
	type rhs struct {
		node       ast.Expr
		returnType string
	}
	var rhsContainer []*rhs
	if len(node.Rhs) == 0 {
		return tables.NewCompilerError(c.fileSet, node, "invalid number of values to assign")
	}
	if node.Tok != token.ASSIGN && node.Tok != token.DEFINE {
		// x op= v: handleVariableAssign reads x, evaluates v and stores the result;
		// v must not be evaluated beforehand (it would be left on the stack).
		if len(node.Lhs) != 1 || len(node.Rhs) != 1 {
			return tables.NewCompilerError(c.fileSet, node, "assignment operation %s requires single-valued expressions", node.Tok)
		}
		if err := c.handleVariableAssign(node.Pos(), node.Tok, node.Rhs[0], node.Lhs[0], ""); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		return nil
	}
	var first ast.Expr = node.Rhs[0]
	if len(node.Rhs) > 1 {
		first = &ast.BadExpr{} // a, b := f(x), g(y): one value each, as below
	}
	switch rhsType := first.(type) {
	case *ast.CallExpr:
		// handle x = f(1, 2)
		// Compile the function call (e.g. 'f(1, 2)')
		if err := c.compile(node.Rhs[0]); err != nil {
			return err
		}
		returnTypes := c.declaredResultTypes(rhsType)
		if len(returnTypes) == 0 && len(node.Lhs) == 1 {
			// a conversion, I(v): its type is known
			if t, ok := c.definitionTable.TypeInference(rhsType); ok && t != "" {
				returnTypes = []string{t}
			}
		}
		if len(returnTypes) == 0 {
			// Callee without a known signature: a function value held in a variable
			// (g := func() int {...}; y := g()), fs[i](), mk()(), methods, package
			// functions. The source is valid Go, so the call yields exactly as many
			// values as the left-hand side.
			returnTypes = make([]string, len(node.Lhs))
			for idx := range returnTypes {
				returnTypes[idx] = tables.InterfaceDefinition
			}
		}
		rhsContainer = make([]*rhs, len(returnTypes))
		for idx := range rhsContainer {
			rhsContainer[idx] = &rhs{node: node.Rhs[0], returnType: returnTypes[idx]}
		}
	case *ast.TypeAssertExpr:
		// handle type assertion like val, ok := i.(ConcreteType)
		// the lhs values can be 1 or 2 (e.g. 'val' or 'val, ok')
		argCount := len(node.Lhs)
		if argCount < 1 || argCount > 2 {
			return tables.NewCompilerError(c.fileSet, node, "invalid number of values to assign")
		}
		hasOk := 0
		if argCount > 1 {
			hasOk = 1
		}
		if err := c.handleTypeAssertExpr(node, rhsType, hasOk); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		rhsContainer = make([]*rhs, len(node.Lhs))
		for idx := range node.Lhs {
			rhsContainer[idx] = &rhs{node: node.Rhs[0], returnType: ""}
		}
	default:
		if index, isIndex := rhsType.(*ast.IndexExpr); isIndex && len(node.Lhs) == 2 && len(node.Rhs) == 1 {
			// v, ok := m[k]
			if err := c.compile(index.X); err != nil {
				return err
			}
			if err := c.compile(index.Index); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpIndexGetOkId); err != nil {
				return err
			}
			rhsContainer = []*rhs{{node: node.Rhs[0]}, {node: node.Rhs[0], returnType: "bool"}}
			break
		}
		if len(node.Lhs) != len(node.Rhs) {
			return tables.NewCompilerError(c.fileSet, node, "invalid number of values to assign")
		}
		rhsContainer = make([]*rhs, len(node.Rhs))
		// Left to right, as in Go: the last value ends on top of the stack, where
		// the assignment loop below (last variable first) expects it, as for the
		// results of a call.
		for i := 0; i < len(node.Rhs); i++ {
			if err := c.compile(node.Rhs[i]); err != nil {
				return err
			}
			// a struct is assigned by value
			if err := emitValueCopy(c.scopes, node.Pos(), node.Rhs[i]); err != nil {
				return err
			}
			rhsContainer[i] = &rhs{node: node.Rhs[i], returnType: ""}
		}
	}

	if len(node.Lhs) != len(rhsContainer) {
		return tables.NewCompilerError(c.fileSet, node, "assignment mismatch: %d variables but %d return values", len(node.Lhs), len(rhsContainer))
	}

	// Handle multiple assignments (e.g. x, y := 1, 2)
	for i := len(node.Lhs) - 1; i >= 0; i-- {
		pos := node.Pos()
		lhs := node.Lhs[i]
		rhsNode := rhsContainer[i].node
		rhsReturnType := rhsContainer[i].returnType
		err := c.handleVariableAssign(pos, node.Tok, rhsNode, lhs, rhsReturnType)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	return nil
}

// CompositeLit processes an AST composite literal, handling slices, arrays, structs, and maps for code compilation.
func (c *Declarations) CompositeLit(node *ast.CompositeLit) error {
	// Handle slice literals like []int{1, 2, 3} where the parser sets Type to nil.
	if node.Type == nil {
		// Assume it's an array/slice literal.
		for _, elt := range node.Elts {
			if err := c.compile(elt); err != nil {
				return err
			}
			if err := emitValueCopy(c.scopes, node.Pos(), elt); err != nil {
				return err
			}
		}
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCreateArrayId, len(node.Elts)); err != nil {
			return err
		}
		return nil
	}
	switch val := node.Type.(type) {
	case *ast.Ident:
		// struct literal (es. MyStruct{...})
		structName := val.Name
		symbol, err := c.scopes.SymbolResolveOrDefine(structName)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, fmt.Sprintf("can't resolve struct name %s: %s", structName, err.Error()))
		}
		c.definitionTable.TypeAssign(symbol, structName)
		structFields, err := c.definitionTable.StructFieldsFromLiteral(structName, node.Elts)
		if err != nil {
			return err
		}
		for _, field := range structFields {
			keyIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, field.FieldName()))
			if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, keyIdx); err != nil {
				return err
			}
			if fieldNode := field.FieldNode(); fieldNode != nil {
				//ast.CompositLit (defined) - ast.Field (empty)
				if err = c.compile(fieldNode); err != nil {
					return err
				}
				if valueExpr, isExpr := fieldNode.(ast.Expr); isExpr {
					if err = emitValueCopy(c.scopes, node.Pos(), valueExpr); err != nil {
						return err
					}
					// P{x: 1} with x a float64: the value takes the type of the field
					if err = c.emitImplicitConvert(node.Pos(), c.fieldType(structName, field.FieldName())); err != nil {
						return err
					}
				}
				if err = c.wrapInterfaceField(node.Pos(), field, fieldNode); err != nil {
					return err
				}
			} else {
				if err = c.emitEmbedded(node.Pos(), field.FieldBase()); err != nil {
					return err
				}
			}
		}
		structNameIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, structName))
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, structNameIdx); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		structLen := len(structFields) * 2
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpCreateStructId, structLen); err != nil {
			return err
		}
		return nil
	case *ast.ArrayType:
		elts, err := c.literalElements(node.Elts)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		for _, elt := range elts {
			if elt == nil { // not listed in a keyed literal ([5]int{1: 10}): the zero value
				if err = c.emitZero(node.Pos(), val.Elt); err != nil {
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
				continue
			}
			elt = withElidedType(elt, val.Elt)
			if err = c.compile(elt); err != nil {
				return err
			}
			if err = emitValueCopy(c.scopes, node.Pos(), elt); err != nil {
				return err
			}
			if err = c.emitImplicitConvert(node.Pos(), val.Elt); err != nil {
				return err
			}
		}
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpCreateArrayId, len(elts)); err != nil {
			return err
		}
		node = &ast.CompositeLit{Type: node.Type, Lbrace: node.Lbrace, Elts: elts, Rbrace: node.Rbrace}
		if val.Len != nil {
			// [N]T{...} or [...]T{...}: a Go array, padded with zero values
			n := len(node.Elts)
			if _, isEllipsis := val.Len.(*ast.Ellipsis); !isEllipsis {
				var err error
				if n, err = c.constInt(val.Len); err != nil {
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
				if len(node.Elts) > n {
					return tables.NewCompilerError(c.fileSet, node, "array index %d out of bounds [0:%d]", n, n)
				}
			}
			if err := c.emitArrayFix(node.Pos(), val.Elt, n); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		}
		return nil
	case *ast.MapType:
		for _, elt := range node.Elts {
			kve := elt.(*ast.KeyValueExpr)
			if err := c.compile(withElidedType(kve.Key, val.Key)); err != nil {
				return err
			}
			if err := c.emitImplicitConvert(node.Pos(), val.Key); err != nil {
				return err
			}
			value := withElidedType(kve.Value, val.Value)
			if err := c.compile(value); err != nil {
				return err
			}
			if err := emitValueCopy(c.scopes, node.Pos(), value); err != nil {
				return err
			}
			if err := c.emitImplicitConvert(node.Pos(), val.Value); err != nil {
				return err
			}
		}
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCreateMapId, len(node.Elts)*2); err != nil {
			return err
		}
		return c.emitElementZero(node.Pos(), val.Value, false)
	case *ast.SelectorExpr:
		if receiverIdent, ok := val.X.(*ast.Ident); ok {
			c.imports.EmitPackage(node.Pos(), receiverIdent.Name, val.Sel.Name)
		}
		return nil
	case *ast.IndexExpr, *ast.IndexListExpr:
		// Explicit generic instantiation: Stack[int]{...}, Pair[K, V]{...}.
		// The runtime representation is type-erased, so the base type name is
		// used exactly as a plain struct literal would.
		structName, ok := tables.GetFuncName(node.Type)
		if !ok {
			return tables.NewCompilerError(c.fileSet, node, "unsupported generic composite literal type: %T", node.Type)
		}
		symbol, err := c.scopes.SymbolResolveOrDefine(structName)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, fmt.Sprintf("can't resolve struct name %s: %s", structName, err.Error()))
		}
		c.definitionTable.TypeAssign(symbol, structName)
		structFields, err := c.definitionTable.StructFieldsFromLiteral(structName, node.Elts)
		if err != nil {
			return err
		}
		for _, field := range structFields {
			keyIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, field.FieldName()))
			if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, keyIdx); err != nil {
				return err
			}
			if fieldNode := field.FieldNode(); fieldNode != nil {
				if err = c.compile(fieldNode); err != nil {
					return err
				}
				if valueExpr, isExpr := fieldNode.(ast.Expr); isExpr {
					if err = emitValueCopy(c.scopes, node.Pos(), valueExpr); err != nil {
						return err
					}
				}
				if err = c.wrapInterfaceField(node.Pos(), field, fieldNode); err != nil {
					return err
				}
			} else {
				if err = c.emitEmbedded(node.Pos(), field.FieldBase()); err != nil {
					return err
				}
			}
		}
		structNameIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, structName))
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, structNameIdx); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		structLen := len(structFields) * 2
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpCreateStructId, structLen); err != nil {
			return err
		}
		return nil
	default:
		return tables.NewCompilerError(c.fileSet, node, "unsupported composite literal type: %T", node.Type)
	}
}

// wrapInterfaceField wraps the value just compiled for an interface-typed field of
// a struct literal (Holder{g: &impl}) into an interface object, as an assignment
// to an interface variable does. Values already of interface type (or of unknown
// type) are left as they are.
func (c *Declarations) wrapInterfaceField(pos token.Pos, field tables.IStructField, value ast.Node) error {
	_, container, kind := field.Options()
	if container != "" || kind != "interface" {
		return nil
	}
	expr, ok := value.(ast.Expr)
	if !ok {
		return nil
	}
	structName, ok := valueStructName(c.scopes, c.definitionTable, expr)
	if !ok {
		return nil
	}
	return c.interfaceWrap(pos, field.FieldBase(), structName)
}

// Field processes the given AST field node and emits the appropriate bytecode based on the field's type.
func (c *Declarations) Field(node *ast.Field) error {
	// Analyze the field type to decide what to emit

	switch typeNode := node.Type.(type) {
	case *ast.StarExpr, *ast.FuncType:
		// nil pointer / nil func
		_, err := c.scopes.SymbolEmit(node.Pos(), native.OpNullId)
		return err
	case *ast.MapType:
		// make(map[K]V)
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCreateMapId, 0); err != nil {
			return err
		}
		return c.emitElementZero(node.Pos(), typeNode.Value, false)
	case *ast.ArrayType:
		if typeNode.Len != nil {
			return c.emitZero(node.Pos(), typeNode) // [N]T
		}
		// make([]T, 0)
		_, err := c.scopes.SymbolEmit(node.Pos(), native.OpCreateArrayId, 0)
		return err
	// 4. IDENTIFIER (Struct or Primitive)
	case *ast.Ident:
		typeName := typeNode.Name

		// Check if it's a Struct (User Defined Type)
		// Note: Here you should use your TypeTable/SymbolTable to know what "typeName" is
		symbol, ok := c.scopes.SymbolResolve(typeName)

		// If it's a STRUCT (and not a pointer, we're in the direct Ident case)
		// We need to generate it recursively!
		if ok && symbol.IsStruct() {
			return c.compileZeroStruct(node.Pos(), typeName)
		}

		// Otherwise it's a Primitive (int, string, bool) or a named type based on one
		return c.emitZero(node.Pos(), typeNode)

	// 5. SELECTOR (e.g. pkg.MyType)
	case *ast.SelectorExpr:
		// Similar handling to Ident, but resolving the package
		// For simplicity here we emit Null or handle the remote struct if you have access
		_, err := c.scopes.SymbolEmit(node.Pos(), native.OpNullId)
		return err

	default:
		return fmt.Errorf("unsupported generated type: %T", node.Type)
	}
}

// KeyValueExpr compiles a key-value pair in a composite literal by processing both the key and the value expressions.
func (c *Declarations) KeyValueExpr(node *ast.KeyValueExpr) error {
	if err := c.compile(node.Key); err != nil {
		return err
	}
	err := c.compile(node.Value)
	return err
}

// StarExpr compiles a pointer dereference expression and pushes the resulting ObjectPointer onto the stack.
func (c *Declarations) StarExpr(node *ast.StarExpr) error {
	// Compiles the expression to the right of the asterisk (e.g. pointer 'p').
	// This will push the ObjectPointer onto the stack.
	if err := c.compile(node.X); err != nil {
		return err
	}
	_, err := c.scopes.SymbolEmit(node.Pos(), native.OpDerefGetId)
	return err
}

// IndexExpr compiles an indexed expression, handling array, map, or slice access and emitting the OpIndexGet instruction.
func (c *Declarations) IndexExpr(node *ast.IndexExpr) error {
	// Compile the indexed object (e.g. myArray). This puts the array, map or slice on the stack.
	if err := c.compile(node.X); err != nil {
		return err
	}
	// Compile the index expression (e.g. i). This puts the index value on the stack.
	if err := c.compile(node.Index); err != nil {
		return err
	}
	// SymbolEmit OpIndexGet instruction. The VM will take the index and container from the stack and perform the access.
	_, err := c.scopes.SymbolEmit(node.Pos(), native.OpIndexGetId)
	return err
}

func (c *Declarations) TypeAssertExpr(node *ast.TypeAssertExpr) error {
	// hasOk = 0: Single value return, panic if assertion fails.
	// hasOk = 1: Two values return (value, ok), used in comma-ok assignments (handled by AssignStmt context or special opcode args).
	// Since this visitor handles the expression in isolation, we default to standard 1-value behavior.
	if err := c.handleTypeAssertExpr(node, node, 0); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	return nil
}

// TypeAssertExpr processes an *ast.TypeAssertExpr node, handling type assertion operations and generating required bytecode.
func (c *Declarations) handleTypeAssertExpr(node ast.Node, assertExpr *ast.TypeAssertExpr, hasOk int) error {
	// "x.(type)" is only valid in type switches, which are handled by TypeSwitchStmt.
	// If Type is nil here, it is a semantic error.

	if assertExpr.Type == nil {
		return fmt.Errorf("use of .(type) outside type switch")
	}

	// 1. Compile the expression 'x' (the interface to be asserted)
	if err := c.compile(assertExpr.X); err != nil {
		return err
	}

	// 2. Resolve the target type name
	targetTypeName, err := tables.GetReceiverType(assertExpr.Type, true)
	if err != nil {
		return err
	}

	// 3. Register the type name in constants
	constIndex := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, targetTypeName))

	// 4. Emit OpTypeAssert
	if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpTypeAssertId, hasOk, constIndex); err != nil {
		return err
	}

	return nil
}

// MapType compiles an AST representation of a map type, emitting its prototype as a constant to the bytecode stack.
func (c *Declarations) MapType(node *ast.MapType) error {
	// Create a static, empty map object to serve as a type descriptor.
	// AddOrGet is used to ensure we only have one such constant.
	mapPrototype := c.gk.NewMap(objects.FrameStatic, make(map[string]objects.IObject))
	constIndex := c.constants.AddOrGet("", mapPrototype)

	// SymbolEmit the opcode to push this constant prototype onto the stack.
	// The 'make' function at runtime will inspect its TypeName.
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, constIndex); err != nil {
		return err
	}
	return nil
}

// ArrayType compiles an array type declaration by creating a constant prototype and emitting the corresponding opcode.
func (c *Declarations) ArrayType(node *ast.ArrayType) error {
	// Create a static, empty map object to serve as a type descriptor.
	// AddOrGet is used to ensure we only have one such constant.
	arrayProtoType := c.gk.NewArray(objects.FrameStatic, []objects.IObject{})
	constIndex := c.constants.AddOrGet("", arrayProtoType)

	// SymbolEmit the opcode to push this constant prototype onto the stack.
	// The 'make' function at runtime will inspect its TypeName.
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, constIndex); err != nil {
		return err
	}
	return nil
}

func (c *Declarations) ChanType(node *ast.ChanType) error {
	chanProtoType := c.gk.NewChan(objects.FrameStatic, 0, "")
	constIndex := c.constants.AddOrGet("", chanProtoType)

	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, constIndex); err != nil {
		return err
	}
	return nil
}

// handleInterfaceDefine binds a concrete symbol to an interface symbol, ensuring the concrete type satisfies the interface.
// It emits the concrete symbol into the current scope and performs the assignment operation.
func (c *Declarations) handleInterfaceDefine(pos token.Pos, iSymbol *tables.Symbol, concreteSymbol *tables.Symbol) error {
	if err := c.scopes.SymbolEmitGet(pos, concreteSymbol); err != nil {
		return err
	}
	if err := c.handleInterfaceAssign(pos, iSymbol, concreteSymbol); err != nil {
		return err
	}
	return nil
}

// handleInterfaceAssign validates and assigns a concrete type to an interface, ensuring the implementation is compatible.
func (c *Declarations) handleInterfaceAssign(pos token.Pos, iSymbol *tables.Symbol, concreteSymbol *tables.Symbol) error {
	return c.interfaceWrap(pos, iSymbol.InterfaceName(), concreteSymbol.MethodTypeName())
}

// interfaceWrap wraps the struct value on top of the stack into an interface
// object of interfaceName, with the method table of structName.
func (c *Declarations) interfaceWrap(pos token.Pos, interfaceName string, structName string) error {
	// Compatibility check
	if !c.definitionTable.StructImplements(structName, interfaceName) {
		return fmt.Errorf("cannot use value of type %s as type %s: %s does not implement %s", structName, interfaceName, structName, interfaceName)
	}
	interfaceDesc, ok := c.definitionTable.InterfaceGet(interfaceName)
	if !ok {
		return fmt.Errorf("internal compiler error: unknown interface %s", interfaceName)
	}
	// At this point, the concrete value (struct) is already on the stack.
	// Now we need to push the (method_name, method_function) pairs for the iTable.
	for _, requiredMethod := range interfaceDesc.Methods {
		// Push method name as string constant
		methodNameConst := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, requiredMethod.Name))
		if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, methodNameConst); err != nil {
			return err
		}
		// Push method function
		mangledMethodName := tables.GetMangledName(structName, requiredMethod.Name)
		methodSymbol, ok := c.scopes.SymbolResolve(mangledMethodName)
		if !ok {
			return fmt.Errorf("internal compiler error: could not resolve method %s for struct %s", requiredMethod.Name, structName)
		}
		if err := c.scopes.SymbolEmitGet(pos, methodSymbol); err != nil {
			return err
		}
	}
	// SymbolEmit OpCreateInterface opcode to create the object
	if _, err := c.scopes.SymbolEmit(pos, native.OpCreateInterfaceId, len(interfaceDesc.Methods)); err != nil {
		return err
	}
	return nil
}

// handleVariableAssignNew processes variable assignment operations, supporting definition, updates, and various LHS types.
// It handles identifiers, indexed expressions, selectors, and dereference expressions, based on token type and context.
// Returns an error if the assignment is invalid or encounters a compile-time/emit-time error.
func (c *Declarations) handleVariableAssignNew(pos token.Pos, tok token.Token, rhsIn ast.Expr, lhsIn ast.Expr, inferredTypeName string) error {
	switch lhs := lhsIn.(type) {
	case *ast.Ident:
		if lhs.Name == tables.UndefinedSymbol {
			if _, err := c.scopes.SymbolEmit(pos, native.OpPopId); err != nil {
				return err
			}
			return nil
		}

		switch tok {
		case token.DEFINE:
			symbol, err := c.scopes.SymbolDefine(lhs.Name)
			if err != nil {
				return err
			}
			c.definitionTable.InferAssign(symbol, inferredTypeName, rhsIn)
			if err = c.scopes.SymbolEmitDefineAndPop(pos, symbol); err != nil {
				return err
			}
			return nil
		case token.ASSIGN:
			symbol, ok := c.scopes.SymbolResolve(lhs.Name)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] undefined variable: %s", lhs.Name)
			}
			if symbol.IsInterface() {
				var rhsName string
				if ident := tables.GetIdent(rhsIn); ident != nil {
					rhsName = ident.Name
				}
				if len(rhsName) == 0 {
					return fmt.Errorf("[handleVariableAssign] cannot assign interface to interface")
				}
				if assignedStructSymbol, ok := c.scopes.SymbolResolve(rhsName); ok && assignedStructSymbol.IsStruct() {
					if err := c.handleInterfaceAssign(pos, symbol, assignedStructSymbol); err != nil {
						return err
					}
				}
			} else {
				c.definitionTable.InferAssign(symbol, inferredTypeName, rhsIn)
			}
			if err := c.scopes.SymbolEmitSetAndPop(pos, symbol); err != nil {
				return err
			}
			return nil
		default:
			symbol, ok := c.scopes.SymbolResolve(lhs.Name)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] undefined variable: %s", lhs.Name)
			}
			if err := c.scopes.SymbolEmitGet(pos, symbol); err != nil {
				return err
			}
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			if err := c.scopes.SymbolEmitSetAndPop(pos, symbol); err != nil {
				return err
			}
			return nil
		}

	case *ast.IndexExpr:
		switch tok {
		case token.DEFINE:
			return fmt.Errorf("[handleVariableAssign] cannot define variable with index assignment using %s", tok)
		case token.ASSIGN:
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if err := c.compile(lhs.Index); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		default:
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if err := c.compile(lhs.Index); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexGetId); err != nil {
				return err
			}
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if err := c.compile(lhs.Index); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		}

	case *ast.SelectorExpr:
		switch tok {
		case token.DEFINE:
			return fmt.Errorf("[handleVariableAssign] cannot define a field using %s", tok)
		case token.ASSIGN:
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			fieldName := lhs.Sel.Name
			keyConst := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, fieldName))
			if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		default:
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			fieldName := lhs.Sel.Name
			keyConst := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, fieldName))
			if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexGetId); err != nil {
				return err
			}
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil { // Field (di nuovo)
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		}

	case *ast.StarExpr:
		switch tok {
		case token.DEFINE:
			return fmt.Errorf("[handleVariableAssign] cannot define a dereferenced variable using %s", tok)
		default:
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if err := c.scopes.SymbolEmitAndPop(pos, native.OpDerefSetId); err != nil {
				return err
			}
			return nil
		}
	default:
		return fmt.Errorf("[handleVariableAssign] unsupported left-hand side in assignment: %T", lhs)
	}
}

// handleVariableAssign handles the assignment of a variable based on its left-hand side and operator token.
func (c *Declarations) handleVariableAssign(pos token.Pos, tok token.Token, rhsIn ast.Expr, lhsIn ast.Expr, inferredTypeName string) error {
	switch lhs := lhsIn.(type) {
	case *ast.Ident:
		if lhs.Name == tables.UndefinedSymbol {
			// if is '_', we don't create a symbol, simply discard the corresponding value from the top of the stack.
			if _, err := c.scopes.SymbolEmit(pos, native.OpPopId); err != nil {
				return err
			}
			return nil
		}
		switch tok {
		case token.DEFINE:
			declType := c.exprType(rhsIn) // x := 1.5, x := uint8(v)
			if _, numeric := objects.NumericKinds[inferredTypeName]; declType == nil && numeric {
				declType = &ast.Ident{NamePos: pos, Name: inferredTypeName} // a, b := f()
			}
			symbol, err := c.scopes.SymbolDefine(lhs.Name)
			if err != nil {
				return err
			}
			symbol.SetDeclType(declType)
			c.definitionTable.InferAssign(symbol, inferredTypeName, rhsIn)
			if err = c.scopes.SymbolEmitDefineAndPop(pos, symbol); err != nil {
				return err
			}
			return nil
		case token.ASSIGN:
			symbol, ok := c.scopes.SymbolResolve(lhs.Name)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] undefined variable: %s", lhs.Name)
			}
			if symbol.IsInterface() {
				var rhsName string
				if ident := tables.GetIdent(rhsIn); ident != nil {
					rhsName = ident.Name
				}
				if len(rhsName) == 0 {
					return fmt.Errorf("[handleVariableAssign] cannot assign interface to interface")
				}
				if assignedStructSymbol, ok := c.scopes.SymbolResolve(rhsName); ok && assignedStructSymbol.IsStruct() {
					if err := c.handleInterfaceAssign(pos, symbol, assignedStructSymbol); err != nil {
						return err
					}
				}
			} else {
				c.definitionTable.InferAssign(symbol, inferredTypeName, rhsIn)
				// f = 1 with f a float64: the value takes the type of the variable
				if err := c.emitImplicitConvert(pos, symbol.DeclType()); err != nil {
					return err
				}
			}
			if err := c.scopes.SymbolEmitSetAndPop(pos, symbol); err != nil {
				return err
			}
			return nil
		default:
			symbol, ok := c.scopes.SymbolResolve(lhs.Name)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] undefined variable: %s", lhs.Name)
			}
			if err := c.scopes.SymbolEmitGet(pos, symbol); err != nil {
				return err
			}
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			if err := c.emitImplicitConvert(pos, symbol.DeclType()); err != nil {
				return err
			}
			if err := c.scopes.SymbolEmitSetAndPop(pos, symbol); err != nil {
				return err
			}
			return nil
		}
	case *ast.IndexExpr:
		// Handles cases like 'myMap[key] = value' or 'mySlice[index] = value'
		switch tok {
		case token.DEFINE:
			return fmt.Errorf("[handleVariableAssign] cannot define variable with index assignment using :=")
		case token.ASSIGN:
			// s[i] = 1 with s a []float64: the value takes the element type
			if err := c.emitImplicitConvert(pos, c.elemType(c.exprType(lhs.X))); err != nil {
				return err
			}
			tempSymbol, err := c.scopes.SymbolDefineUnique("__tmp_index_assign_rhs_")
			if err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitSetAndPop(pos, tempSymbol); err != nil {
				return err
			}
			if err = c.compile(lhs.X); err != nil { // Compiles 'm'
				return err
			}
			if err = c.compile(lhs.Index); err != nil { // Compiles "three"
				return err
			}
			if err = c.scopes.SymbolEmitGet(pos, tempSymbol); err != nil {
				return err
			}
			if _, err = c.scopes.SymbolEmit(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		default:
			// Handles a[i] op= v: OpIndexSet takes the container, the index and,
			// on top, the value a[i] op v.
			for _, e := range []ast.Expr{lhs.X, lhs.Index, lhs.X, lhs.Index} { // a i a i
				if err := c.compile(e); err != nil {
					return err
				}
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexGetId); err != nil { // a i a[i]
				return err
			}
			if err := c.compile(rhsIn); err != nil { // v
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		}
	case *ast.SelectorExpr:
		// A field promoted from an embedded struct is written through its explicit path.
		lhs = promoteSelector(c.scopes, c.definitionTable, lhs)
		switch tok {
		case token.DEFINE:
			return fmt.Errorf("[handleVariableAssign] cannot define a field with :=")
		case token.ASSIGN:
			// s.f = 1 with f a float64: the value takes the type of the field
			if base, ok := exprStructName(c.scopes, c.definitionTable, lhs.X); ok {
				if err := c.emitImplicitConvert(pos, c.fieldType(base, lhs.Sel.Name)); err != nil {
					return err
				}
			}
			// Try to use the fast path for simple receivers (e.g. myVar.Field). Only a
			// plain identifier qualifies: for d.Base.id the receiver is d.Base, whose
			// GetIdent would be the type name Base.
			if receiverIdent, isIdent := lhs.X.(*ast.Ident); isIdent {
				// The fast path assigns into the slot of a plain local or a
				// global; free and boxed locals (cells) take the general path.
				if symbol, ok := c.scopes.SymbolResolve(receiverIdent.Name); ok &&
					((symbol.Scope() == tables.LocalScope && !symbol.Boxed()) || symbol.Scope() == tables.GlobalScope) {
					// It's a known symbol, use specific Op...SelSet opcodes
					// RHS value is already on stack, leave it there push the field name as key.
					lhsFieldName := lhs.Sel.Name
					keyConst := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, lhsFieldName))
					if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil {
						return err
					}
					// Stack is now: [..., value, "lhsFieldName"]
					const numSelectors = 1
					op := native.OpLocalIndexId
					if symbol.Scope() == tables.GlobalScope {
						op = native.OpGlobalIndexId
					}
					if _, err := c.scopes.SymbolEmit(pos, op, numSelectors, symbol.Index()); err != nil {
						return err
					}
					return nil
				}
			}

			// fallback to a general path for complex receivers (e.g. mySlice[0].Field)
			tmpSymbol, err := c.scopes.SymbolDefineUnique("__tmp_selector_assign_rhs_")
			if err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitSet(pos, tmpSymbol); err != nil {
				return err
			}
			if err = c.compile(lhs.X); err != nil {
				return err
			}
			lshFieldName := lhs.Sel.Name
			keyConst := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, lshFieldName))
			if _, err = c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitGet(pos, tmpSymbol); err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitAndPop(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		default:
			// Handles s.Field += v
			if err := c.compile(lhs.X); err != nil { // s
				return err
			}
			lshFieldName := lhs.Sel.Name
			keyConst := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, lshFieldName))
			if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil {
				return err
			}
			if _, err := c.scopes.SymbolEmit(pos, native.OpIndexGetId); err != nil {
				return err
			}
			if err := c.compile(rhsIn); err != nil { // v
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			tmpResultSymbol, err := c.scopes.SymbolDefineUnique("__tmp_selector_assign_rhs_")
			if err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitSet(pos, tmpResultSymbol); err != nil {
				return err
			}
			if err = c.compile(lhs.X); err != nil { // s
				return err
			}
			if _, err = c.scopes.SymbolEmit(pos, native.OpConstantId, keyConst); err != nil { // Field
				return err
			}
			if err = c.scopes.SymbolEmitGet(pos, tmpResultSymbol); err != nil {
				return err
			}
			if err = c.scopes.SymbolEmitAndPop(pos, native.OpIndexSetId); err != nil {
				return err
			}
			return nil
		}
	case *ast.StarExpr:
		// Handles cases like '*myVar = ...'
		switch tok {
		case token.DEFINE:
			return fmt.Errorf("[handleVariableAssign] cannot define a variable with dereference")
		case token.ASSIGN:
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if err := c.scopes.SymbolEmitAndPop(pos, native.OpDerefSetId); err != nil {
				return err
			}
			return nil
		default:
			// *p op= v: *p = *p op v
			if err := c.compile(lhs); err != nil {
				return err
			}
			if err := c.compile(rhsIn); err != nil {
				return err
			}
			adapter, ok := BinaryAdapterFor(tok)
			if !ok {
				return fmt.Errorf("[handleVariableAssign] unsupported assignment operator: %s", tok)
			}
			if _, err := c.scopes.SymbolEmit(pos, adapter.op, adapter.arguments...); err != nil {
				return err
			}
			if err := c.compile(lhs.X); err != nil {
				return err
			}
			if err := c.scopes.SymbolEmitAndPop(pos, native.OpDerefSetId); err != nil {
				return err
			}
			return nil
		}
	default:
		return fmt.Errorf("[handleVariableAssign] unsupported left-hand side in assignment: %T", lhs)
	}
}

// literalElements lays out the elements of a slice or array literal by index:
// []T{a, 5: b, c} puts a at 0, b at 5 and c at 6. Indices not listed are nil
// (their zero value). Without keys the elements are returned as they are.
func (c *Declarations) literalElements(elts []ast.Expr) ([]ast.Expr, error) {
	keyed := false
	for _, e := range elts {
		if _, ok := e.(*ast.KeyValueExpr); ok {
			keyed = true
			break
		}
	}
	if !keyed {
		return elts, nil
	}
	var out []ast.Expr
	next := 0
	for _, e := range elts {
		value := e
		if kv, ok := e.(*ast.KeyValueExpr); ok {
			idx, err := c.constInt(kv.Key)
			if err != nil {
				return nil, fmt.Errorf("index must be a non-negative integer constant")
			}
			next, value = idx, kv.Value
		}
		for len(out) <= next {
			out = append(out, nil)
		}
		if out[next] != nil {
			return nil, fmt.Errorf("duplicate index %d in array or slice literal", next)
		}
		out[next] = value
		next++
	}
	return out, nil
}

// compileZeroStruct generates code for initializing a struct with zero-values for all its fields based on its definition.
// It retrieves the struct's fields, emits key-value pairs for each field, and creates the struct instance.
func (c *Declarations) compileZeroStruct(pos token.Pos, structName string) error {
	// 1. Retrieve struct definition from the table
	// Note: StructFieldsFromLiteral is used "empty" to get the fields
	// Or better: use a direct method c.definitionTable.GetFields(structName)
	// We use StructFieldsFromLiteral passing nil as 'elts' if supported, or a dedicated method.
	structFields, err := c.definitionTable.StructFieldsFromLiteral(structName, nil)
	if err != nil {
		return fmt.Errorf("cannot resolve default struct for %s: %v", structName, err)
	}

	// 2. Iterate over ALL fields to generate their zero-values
	for _, field := range structFields {
		// Emit Key
		keyIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, field.FieldName()))
		if _, err = c.scopes.SymbolEmit(pos, native.OpConstantId, keyIdx); err != nil {
			return err
		}

		// Emit Value (Recursion!)
		// Here too we need to decide if it's a nested struct or a primitive
		isPtr, container, kind := field.Options()
		if decl, ok := field.FieldNode().(*ast.Field); ok {
			// the zero value of the declared type ([]T, map[K]V, [N]T, ...)
			if err = c.Field(decl); err != nil {
				return err
			}
		} else if !isPtr && container == "" && kind == "struct" {
			// RECURSION: A struct inside a struct
			if err = c.compileZeroStruct(pos, field.FieldBase()); err != nil {
				return err
			}
		} else {
			// Primitive / Container / Pointer -> Zero Value
			if err = c.emitEmbedded(pos, field.FieldBase()); err != nil {
				return err
			}
		}
	}

	// 3. Emit struct name (Optional, depends on your OpCreateStruct)
	nameIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, structName))
	if _, err = c.scopes.SymbolEmit(pos, native.OpConstantId, nameIdx); err != nil {
		return err
	}

	// 4. Emit struct creation
	// Len * 2 because we emitted (Key, Value) for each field
	if _, err = c.scopes.SymbolEmit(pos, native.OpCreateStructId, len(structFields)*2); err != nil {
		return err
	}

	return nil
}

// emitEmbedded attempts to emit an embedded reference at the specified position and returns success status and possible error.
func (c *Declarations) emitEmbedded(pos token.Pos, id string) error {
	ref := strings.TrimSpace(strings.ToLower(id))
	if valIdx, ok := c.initRef[ref]; ok {
		_, err := c.scopes.SymbolEmit(pos, native.OpConstantId, valIdx)
		return err
	}
	_, err := c.scopes.SymbolEmit(pos, native.OpNullId)
	return err
}

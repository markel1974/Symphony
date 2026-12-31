package tables

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/markel1974/symphony/src/nexus/vm/objects"
)

// DefinitionTable is a composite structure for managing scopes, structs, interfaces, and access control through an IGateKeeper.
type DefinitionTable struct {
	gk             objects.IGateKeeper
	scopes         *Scopes
	structTable    *StructTable
	interfaceTable *InterfaceTable
}

// NewDefinitionTable initializes and returns a pointer to a DefinitionTable with the provided IGateKeeper and Scopes instances.
func NewDefinitionTable(gk objects.IGateKeeper, scopes *Scopes) *DefinitionTable {
	structTable := NewStructTable(gk, scopes)
	interfaceTable := NewInterfaceTable(gk, scopes)
	return &DefinitionTable{
		gk:             gk,
		scopes:         scopes,
		structTable:    structTable,
		interfaceTable: interfaceTable,
	}
}

// Assign assigns a type to the given symbol based on whether the type is an interface or not.
func (f *DefinitionTable) Assign(symbol *Symbol, typeName string) error {
	isInterface := f.interfaceTable.Has(typeName)
	if isInterface {
		f.InterfaceAssign(symbol, typeName)
	} else {
		f.TypeAssign(symbol, typeName)
	}
	return nil
}

// InferAssign assigns a type to the given symbol by inferring the type from an expression if not explicitly provided.
func (f *DefinitionTable) InferAssign(symbol *Symbol, inferredTypeName string, rhsIn ast.Expr) {
	if len(inferredTypeName) == 0 {
		if inferredTypeName, _ = f.TypeInference(rhsIn); len(inferredTypeName) == 0 {
			return
		}
	}
	if f.interfaceTable.Has(inferredTypeName) {
		f.InterfaceAssign(symbol, inferredTypeName)
		return
	}
	f.TypeAssign(symbol, inferredTypeName)
}

// InterfaceAssign assigns an interface type to the given symbol, updating its return types, interface, and object representation.
func (f *DefinitionTable) InterfaceAssign(symbol *Symbol, interfaceName string) {
	symbol.SetReturnTypes([]string{interfaceName})
	symbol.SetInterface(interfaceName)
	symbol.SetObject(f.gk.NewString(objects.FrameStatic, interfaceName+":"+symbol.Name()))
}

// TypeAssign assigns a type to a symbol by setting its return types and object, and binds it to a struct if applicable.
func (f *DefinitionTable) TypeAssign(symbol *Symbol, typeName string) {
	symbol.SetReturnTypes([]string{typeName})
	symbol.SetObject(f.gk.NewString(objects.FrameStatic, typeName+":"+symbol.Name()))
	//assign struct if present in struct table
	f.structTable.BindSymbol(symbol, typeName)
}

// StructBindSymbol binds a given struct symbol to its corresponding type name in the struct table.
func (f *DefinitionTable) StructBindSymbol(symbol *Symbol, typeName string) {
	symbol.SetObject(f.gk.NewString(objects.FrameStatic, typeName+":"+symbol.Name()))
	f.structTable.BindSymbol(symbol, typeName)
}

// StructHas checks if a struct with the given name exists in the struct table.
func (f *DefinitionTable) StructHas(name string) bool {
	return f.structTable.Has(name)
}

// StructIsBuiltin checks if a struct with the given name is considered a built-in type in the struct table.
func (f *DefinitionTable) StructIsBuiltin(name string) bool {
	return f.structTable.IsBuiltin(name)
}

// NamedAdd adds a named non-struct type (type Color int) to the type table.
func (f *DefinitionTable) NamedAdd(name string, underlying ast.Expr) {
	f.structTable.AddNamed(name, underlying)
}

// NamedUnderlying returns the definition of the named non-struct type name
// (int for type Color int) and whether name is one.
func (f *DefinitionTable) NamedUnderlying(name string) (ast.Expr, bool) {
	sd, ok := f.structTable.Get(name)
	if !ok || sd.Type() != StructTypeNamed {
		return nil, false
	}
	return sd.underlying, true
}

// StructAdd adds a new struct with the given name to the struct table.
func (f *DefinitionTable) StructAdd(name string) {
	f.structTable.AddStruct(name)
}

// StructSetTypeParams records the type parameter names on a generic struct
// definition in the struct table.
func (f *DefinitionTable) StructSetTypeParams(name string, params []string) {
	if sd, ok := f.structTable.Get(name); ok {
		sd.SetTypeParams(params)
	}
}

// StructAddField adds a new field to a struct definition in the struct table using the provided field details and base type.
func (f *DefinitionTable) StructAddField(name string, fieldName string, baseStruct string, node ast.Node, nodeType ast.Expr) {
	// Surface Check
	isPointer := false
	container := ""
	kind := ""

	switch nodeType.(type) {
	case *ast.StarExpr:
		isPointer = true
	case *ast.MapType:
		container = "map"
	case *ast.ArrayType:
		container = "array"
	}

	sd := f.structTable.AddStruct(name)
	var field IStructField = nil
	if s, ok := f.structTable.Get(baseStruct); ok {
		field = s.FieldClone()
		kind = "struct"
	} else if i, ok := f.interfaceTable.Get(baseStruct); ok {
		field = i.FieldClone()
		kind = "interface"
	} else {
		field = NewStructField(baseStruct)
		kind = baseStruct
	}
	field.SetFieldName(fieldName)
	field.SetFieldNode(node)
	field.SetOptions(isPointer, container, kind)
	sd.AddField(field)
}

// StructKeys returns a list of all the keys present in the struct table.
func (f *DefinitionTable) StructKeys() []string {
	return f.structTable.Keys()
}

// StructSetImplementations sets the struct implementations mapping in the struct table.
func (f *DefinitionTable) StructSetImplementations(impls map[string][]string) {
	f.structTable.SetImplementations(impls)
}

// StructFieldsFromLiteral retrieves the fields of a struct from its literal representation using provided expressions.
func (f *DefinitionTable) StructFieldsFromLiteral(structName string, eltS []ast.Expr) ([]IStructField, error) {
	return f.structTable.FieldsFromLiteral(structName, eltS)
}

// StructTypeNameFromSymbolField retrieves the type name of a struct field by its symbol and field name.
// Returns the type name and a boolean indicating success.
func (f *DefinitionTable) StructTypeNameFromSymbolField(name string, fieldName string) (string, bool) {
	return f.structTable.TypeNameFromSymbolField(name, fieldName)
}

// StructImplements checks if a given struct implements a specified interface and returns a boolean result.
func (f *DefinitionTable) StructImplements(structName string, interfaceName string) bool {
	return f.structTable.Implements(structName, interfaceName)
}

// InterfaceAdd adds a new interface with the specified name and AST node to the interface table. Returns an error if it fails.
func (f *DefinitionTable) InterfaceAdd(name string, node *ast.InterfaceType) error {
	return f.interfaceTable.Add(name, node)
}

// StructGet retrieves the struct definition by name from the struct table and indicates its existence.
func (f *DefinitionTable) StructGet(name string) (*Struct, bool) {
	return f.structTable.Get(name)
}

// GenericParamCount returns the number of type parameters declared by the
// named type when it is a generic type declaration; 0 otherwise.
func (f *DefinitionTable) GenericParamCount(name string) int {
	return f.structTable.GenericParamCount(name)
}

// GenericParams returns the type parameter names declared by the named type
// when it is a generic type declaration; nil otherwise.
func (f *DefinitionTable) GenericParams(name string) []string {
	return f.structTable.GenericParams(name)
}

// InterfaceGet retrieves the interface definition by name from the interface table and indicates its existence.
func (f *DefinitionTable) InterfaceGet(name string) (*InterfaceDescription, bool) {
	return f.interfaceTable.Get(name)
}

// InterfaceContainer retrieves the internal container that maps interface names to their descriptions.
func (f *DefinitionTable) InterfaceContainer() map[string]*InterfaceDescription {
	return f.interfaceTable.Container()
}

// basicTypes are Go's predeclared basic types.
var basicTypes = map[string]bool{
	"int": true, "int8": true, "int16": true, "int32": true, "int64": true,
	"uint": true, "uint8": true, "uint16": true, "uint32": true, "uint64": true, "uintptr": true,
	"float32": true, "float64": true, "string": true, "bool": true, "byte": true, "rune": true,
}

// basicLitTypes are the default types of untyped literals.
var basicLitTypes = map[token.Token]string{
	token.INT: "int", token.FLOAT: "float64", token.STRING: "string", token.CHAR: "rune",
}

// TypeInference determines the type of the given expression and returns the type name and a boolean indicating success.
func (f *DefinitionTable) TypeInference(expr ast.Expr) (string, bool) {
	var ret string
	switch rhs := expr.(type) {
	case *ast.BasicLit:
		ret = basicLitTypes[rhs.Kind]
	case *ast.BinaryExpr:
		switch rhs.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			ret = "bool"
		default:
			if t, ok := f.TypeInference(rhs.X); ok && basicTypes[t] {
				ret = t
			} else if t, ok := f.TypeInference(rhs.Y); ok && basicTypes[t] {
				ret = t
			}
		}
	case *ast.Ident:
		if v, ok := f.scopes.SymbolResolve(rhs.Name); ok {
			ret = v.MethodTypeName()
			if t, known := v.ReturnTypeFirst(); ret == "" && known && basicTypes[t] && !v.Constant() {
				ret = t // a variable of a basic type
			}
		}
	case *ast.CompositeLit: // es. MyStruct{...}
		if ident := GetIdent(rhs.Type); ident != nil {
			ret = ident.Name
		}
		if arr, ok := rhs.Type.(*ast.ArrayType); ok && arr.Len != nil && basicTypes[ret] {
			ret = "" // [N]int{...} is an array (a value copied on assignment), not an int
		}
	case *ast.CallExpr: // es. NewStruct()
		if fun, ok := rhs.Fun.(*ast.Ident); ok && len(rhs.Args) == 1 && f.interfaceTable.Has(fun.Name) {
			ret = fun.Name // conversion to an interface type: Stringer(v)
			break
		}
		if fun, ok := rhs.Fun.(*ast.Ident); ok && len(rhs.Args) == 1 {
			if _, named := f.NamedUnderlying(fun.Name); named {
				ret = fun.Name // conversion to a named type: Color(2)
				break
			}
			if _, numeric := objects.NumericKinds[fun.Name]; numeric {
				if _, shadowed := f.scopes.SymbolResolve(fun.Name); !shadowed {
					ret = fun.Name // a numeric conversion: uint8(x)
					break
				}
			}
			if sym, ok := f.scopes.SymbolResolve(fun.Name); ok && sym.StructName() == fun.Name && len(sym.ReturnTypes()) == 0 {
				ret = fun.Name // conversion to a struct type: A(b)
				break
			}
		}
		if ident := GetIdent(rhs.Fun); ident != nil {
			if funcSymbol, ok := f.scopes.SymbolResolve(ident.Name); ok && len(funcSymbol.ReturnTypes()) > 0 {
				// We assume the first return type
				returnType := funcSymbol.ReturnTypes()[0]
				// Verify if the returned type is a struct or a basic type
				if typeSymbol, ok := f.scopes.SymbolResolve(returnType); ok && typeSymbol.MethodTypeName() != "" {
					ret = returnType // a struct or a named type
				} else if basicTypes[returnType] {
					ret = returnType
				}
			}
		}
	case *ast.UnaryExpr: // es. &MyStruct{}, &x, &s.f
		if rhs.Op == token.AND {
			if compLit, ok := rhs.X.(*ast.CompositeLit); ok {
				if ident := GetIdent(compLit.Type); ident != nil {
					if returnSymbol, ok := f.scopes.SymbolResolve(ident.Name); ok && returnSymbol.IsStruct() {
						ret = returnSymbol.Name()
					}
				}
			} else {
				// the struct a pointer points to (pointer and value share the type name)
				return f.TypeInference(rhs.X)
			}
		}
	case *ast.StarExpr: // *p
		return f.TypeInference(rhs.X)
	case *ast.ParenExpr:
		return f.TypeInference(rhs.X)
	case *ast.SelectorExpr: // s.f with f a struct-typed field
		if base, ok := f.TypeInference(rhs.X); ok {
			if sd, ok := f.structTable.Get(base); ok {
				for _, field := range sd.Fields() {
					if field.FieldName() != rhs.Sel.Name {
						continue
					}
					if _, container, kind := field.Options(); container == "" && kind == "struct" {
						ret = field.FieldBase()
					}
					break
				}
			}
		}
	case *ast.TypeAssertExpr:
		if ident := GetIdent(rhs.Type); ident != nil {
			if returnSymbol, ok := f.scopes.SymbolResolve(ident.Name); ok && returnSymbol.IsStruct() {
				ret = returnSymbol.Name()
			}
		}
	}
	if len(ret) == 0 {
		return "", false
	}
	return ret, true
}

// Finalize performs the final resolution and layout of all struct and interface definitions. It resolves references and computes sizes.
func (f *DefinitionTable) Finalize() error {
	// PHASE 1: Linker (Reference Resolution)
	keys := f.structTable.Keys() // Assume it returns []string
	for _, structName := range keys {
		structDef, _ := f.structTable.Get(structName)

		// Note: structDef must expose Fields() as []IStructField
		for _, field := range structDef.Fields() {
			// If the field is not yet linked to a real definition...
			if field.IsPlaceholder() {
				baseName := field.FieldBase()
				// Look for the definition in the tables
				if baseDef, ok := f.structTable.Get(baseName); ok {
					field.BindDefinition(baseDef)
				} else if interfaceDef, ok := f.interfaceTable.Get(baseName); ok {
					// If you support interfaces as fields
					field.BindDefinition(interfaceDef)
				} else {
					//check if embedded type or undefined
					continue
					//return fmt.Errorf("type '%s' undefined in struct '%s'", baseName, structName)
				}
			}
		}
	}

	// PHASE 2: Layout Engine (Size Calculation)
	visiting := make(map[string]bool)
	for _, structName := range keys {
		if err := f.computeLayout(structName, visiting); err != nil {
			return err
		}
	}
	return nil
}

// computeLayout calculates the memory layout of a struct by determining field offsets and total size recursively.
// It checks for recursive value types and handles both primitive and embedded value fields.
func (f *DefinitionTable) computeLayout(structName string, visiting map[string]bool) error {
	structDef, _ := f.structTable.Get(structName)

	// If the struct already has a calculated size, exit
	// (Assume StructDefinition has an IsFinalized method or check size > 0)
	if structDef.IsFinalized() {
		return nil
	}

	if visiting[structName] {
		return fmt.Errorf("recursive value type detected: %s (use a pointer instead)", structName)
	}
	visiting[structName] = true

	currentOffset := 0
	for _, field := range structDef.Fields() {
		field.SetOffset(currentOffset)
		if pointer, _, _ := field.Options(); pointer {
			currentOffset += 8 // Pointer (64-bit)
		} else {
			// It's an embedded value. We need to know how large the base type is.
			def := field.Definition()
			// Cast to *StructDefinition (you need to handle the Interface case separately if needed)
			if sDef, ok := def.(*Struct); ok {
				// Recursion: calculate the child's layout if not ready
				if !sDef.IsFinalized() {
					if err := f.computeLayout(sDef.Name(), visiting); err != nil {
						return err
					}
				}
				currentOffset += sDef.TotalSize()
			}
		}
	}

	structDef.SetTotalSize(currentOffset)
	structDef.SetFinalized(true)
	delete(visiting, structName)

	//fmt.Println("------ ENCODING ----", structDef.Name())
	//encoder := JsonSchemaEncoder{}
	//testResult, _ := encoder.Encode(structDef.Fields())
	//fmt.Println(string(testResult))
	return nil
}

// Dump prints the definitions of all structs in the struct table by analyzing their fields and formatting them as output.
func (f *DefinitionTable) Dump() {
	structAnalyzer := NewStructAnalyzer()
	for _, structName := range f.structTable.Keys() {
		structDef, _ := f.structTable.Get(structName)
		data, _ := structAnalyzer.Dump(structDef.Fields())
		fmt.Println(structName, string(data))
	}
}

/*
// Retrieve retrieves encoded definitions from the struct table and returns them as a slice of IObject instances.
func (f *DefinitionTable) Retrieve() []objects.IObject {
	var out []objects.IObject
	encoder := JsonSchemaEncoder{}
	for _, structName := range f.structTable.Keys() {
		structDef, _ := f.structTable.Get(structName)
		data, _ := encoder.Encode(structDef.Fields())
		result := f.gk.NewString(objects.FrameStatic, string(data))
		out = append(out, result)
	}
	return out
}
*/

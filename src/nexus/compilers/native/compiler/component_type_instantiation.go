package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"strconv"
	"strings"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
)

// genericInstantiator resolves explicit generic instantiations (e.g. Max[int](3, 7),
// Pair[string, int]{...}, Stack[int].Push(v)) into concrete types.
//
// The runtime representation is fully type-erased: a generic function is compiled
// exactly once with its type parameters treated as opaque identifiers, and calls
// compile to the same bytecode as any other call. The only role of this component
// is to (a) accept the explicit instantiation syntax at parse time and (b) keep the
// type table coherent when generic types are used (Stack[int] etc.).
type genericInstantiator struct {
	gk              objects.IGateKeeper
	constants       *tables.Constants
	scopes          *tables.Scopes
	definitionTable *tables.DefinitionTable
	functionTable   *tables.FunctionTable
}

// newGenericInstantiator creates a new genericInstantiator.
func newGenericInstantiator(gk objects.IGateKeeper, constants *tables.Constants, scopes *tables.Scopes, definitionTable *tables.DefinitionTable, functionTable *tables.FunctionTable) *genericInstantiator {
	return &genericInstantiator{
		gk:              gk,
		constants:       constants,
		scopes:          scopes,
		definitionTable: definitionTable,
		functionTable:   functionTable,
	}
}

// IsGenericCall reports whether expr is a call whose Fun is an explicit generic
// instantiation: *ast.IndexExpr or *ast.IndexListExpr (e.g. Max[int](...),
// Pair[string, int](...)).
func (gi *genericInstantiator) IsGenericCall(expr *ast.CallExpr) bool {
	switch expr.Fun.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		return true
	default:
		return false
	}
}

// IsGenericIndex reports whether expr uses the explicit generic instantiation
// syntax on a type or selector (e.g. Stack[int]{...}, Stack[int].Push(v)).
func (gi *genericInstantiator) IsGenericIndex(expr ast.Expr) bool {
	switch expr.(type) {
	case *ast.IndexExpr, *ast.IndexListExpr:
		return true
	default:
		return false
	}
}

// ConcreteTypes returns the concrete types requested by an explicit instantiation.
// Type arguments may be identifiers (Max[int]), type expressions (Pair[[]string]),
// or omitted entirely (Go 1.21+ inferred instantiation is not applicable here:
// only explicit args are supported).
func (gi *genericInstantiator) ConcreteTypes(fun ast.Expr) ([]string, error) {
	switch f := fun.(type) {
	case *ast.IndexExpr:
		t, err := gi.typeString(f.Index)
		if err != nil {
			return nil, err
		}
		return []string{t}, nil
	case *ast.IndexListExpr:
		types := make([]string, 0, len(f.Indices))
		for _, idx := range f.Indices {
			t, err := gi.typeString(idx)
			if err != nil {
				return nil, err
			}
			types = append(types, t)
		}
		return types, nil
	default:
		return nil, fmt.Errorf("not a generic instantiation: %T", fun)
	}
}

// typeString renders an AST type expression (or identifier) to the internal type
// string representation used by the definition table.
func (gi *genericInstantiator) typeString(expr ast.Expr) (string, error) {
	switch t := expr.(type) {
	case *ast.Ident:
		return t.Name, nil
	case *ast.SelectorExpr:
		pkg := ""
		if id, ok := t.X.(*ast.Ident); ok {
			pkg = id.Name
		}
		return gi.qualify(pkg, t.Sel.Name), nil
	case *ast.StarExpr:
		inner, err := gi.typeString(t.X)
		if err != nil {
			return "", err
		}
		return "*" + inner, nil
	case *ast.ArrayType:
		if t.Len != nil {
			return "", fmt.Errorf("generic instantiation with array length not supported")
		}
		inner, err := gi.typeString(t.Elt)
		if err != nil {
			return "", err
		}
		return tables.ArrayDefinition + inner, nil
	case *ast.MapType:
		key, err := gi.typeString(t.Key)
		if err != nil {
			return "", err
		}
		val, err := gi.typeString(t.Value)
		if err != nil {
			return "", err
		}
		return "map[" + key + "]" + val, nil
	case *ast.InterfaceType:
		return tables.InterfaceDefinition, nil
	case *ast.Ellipsis:
		inner, err := gi.typeString(t.Elt)
		if err != nil {
			return "", err
		}
		return "..." + inner, nil
	default:
		return "", fmt.Errorf("unsupported type expression in generic instantiation: %T", expr)
	}
}

// qualify prefixes a type with its package name when it refers to an imported
// package type; otherwise returns the bare name.
func (gi *genericInstantiator) qualify(pkg, name string) string {
	if pkg == "" {
		return name
	}
	// Imported types are stored qualified in the definition table; keep the
	// same convention as the rest of the compiler.
	return pkg + "." + name
}

// GenericTypeParams extracts the type parameter names from a generic FuncDecl or
// TypeSpec. Returns nil for non-generic declarations.
func GenericTypeParams(decl *ast.FuncDecl) []string {
	if decl == nil || decl.Type.TypeParams == nil {
		return nil
	}
	return typeParamNames(decl.Type.TypeParams)
}

// GenericTypeSpecParams extracts the type parameter names from a generic TypeSpec.
func GenericTypeSpecParams(spec *ast.TypeSpec) []string {
	if spec == nil || spec.TypeParams == nil {
		return nil
	}
	return typeParamNames(spec.TypeParams)
}

// typeParamNames renders the declared type parameters to their identifier names.
func typeParamNames(fields *ast.FieldList) []string {
	if fields == nil {
		return nil
	}
	names := make([]string, 0, len(fields.List))
	for _, field := range fields.List {
		for _, name := range field.Names {
			names = append(names, name.Name)
		}
	}
	return names
}

// findGenericFunc resolves a generic function by name. It searches the function
// table (where all declared functions live) and returns the matching function
// description when available.
func (gi *genericInstantiator) findGenericFunc(name string) *tables.FunctionDescription {
	return gi.functionTable.GetByName(name)
}

// ResolveGenericCallType determines the concrete return type of an explicitly
// instantiated generic call. It looks up the generic function in the symbol
// table, maps the requested concrete type arguments to the declared type
// parameters, and returns the concrete return type(s).
//
// Returns ("", false) when the callee cannot be resolved (the caller falls back
// to the normal inference path).
func (gi *genericInstantiator) ResolveGenericCallType(callee string, concrete []string) (string, bool) {
	fd := gi.findGenericFunc(callee)
	if fd == nil || fd.FuncDecl == nil || fd.FuncDecl.Type.TypeParams == nil {
		return "", false
	}
	params := GenericTypeParams(fd.FuncDecl)
	if len(params) == 0 || len(concrete) != len(params) {
		return "", false
	}
	// Map type parameter name -> concrete type.
	binding := make(map[string]string, len(params))
	for i, p := range params {
		binding[p] = concrete[i]
	}
	// Resolve the declared return type(s).
	returnTypes := make([]string, 0, len(fd.ReturnTypes))
	for _, rt := range fd.ReturnTypes {
		returnTypes = append(returnTypes, substituteType(rt, binding))
	}
	switch len(returnTypes) {
	case 0:
		return "", true
	case 1:
		return returnTypes[0], true
	default:
		return strings.Join(returnTypes, ","), true
	}
}

// substituteType replaces every occurrence of a type parameter identifier in a
// type string with its concrete type. Type parameters are plain identifiers
// (T, K, V, ...), so a simple token-wise substitution is safe.
func substituteType(t string, binding map[string]string) string {
	if len(binding) == 0 || !strings.ContainsAny(t, "T") {
		// Fast path: no binding or no plausible param char.
		return substituteTypeSlow(t, binding)
	}
	return substituteTypeSlow(t, binding)
}

// substituteTypeSlow performs the actual substitution. It splits the type string
// into tokens (identifiers, punctuation) and replaces identifier tokens that
// appear in the binding map.
func substituteTypeSlow(t string, binding map[string]string) string {
	if len(binding) == 0 {
		return t
	}
	var sb strings.Builder
	i := 0
	for i < len(t) {
		ch := t[i]
		if isIdentStart(ch) {
			j := i
			for j < len(t) && isIdentChar(t[j]) {
				j++
			}
			word := t[i:j]
			if concrete, ok := binding[word]; ok {
				sb.WriteString(concrete)
			} else {
				sb.WriteString(word)
			}
			i = j
			continue
		}
		sb.WriteByte(ch)
		i++
	}
	return sb.String()
}

func isIdentStart(ch byte) bool {
	return ch == '_' || (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z')
}

func isIdentChar(ch byte) bool {
	return isIdentStart(ch) || (ch >= '0' && ch <= '9')
}

// ResolveGenericMethodType determines the receiver type of a method call on an
// explicitly instantiated generic type (e.g. Stack[int].Push). It returns the
// concrete receiver type string, or ("", false) when not resolvable.
func (gi *genericInstantiator) ResolveGenericMethodType(typeName string, concrete []string) (string, bool) {
	if len(concrete) == 0 {
		return "", false
	}
	// Build the concrete type name: Stack[int] -> Stack.
	base := typeName
	if idx := strings.IndexByte(base, '['); idx >= 0 {
		base = base[:idx]
	}
	// Find the generic type spec in the definition table.
	structDef, ok := gi.definitionTable.StructGet(base)
	if !ok {
		return "", false
	}
	params := structDef.TypeParams()
	if len(params) == 0 || len(concrete) != len(params) {
		return "", false
	}
	binding := make(map[string]string, len(params))
	for i, p := range params {
		binding[p] = concrete[i]
	}
	// The concrete receiver type is the base type parameterised; for method
	// lookup we only need the base name (the runtime is type-erased).
	return base, true
}

// Setup satisfies IComponent. The generic instantiator has no per-file state,
// so this is a no-op.
func (gi *genericInstantiator) Setup(fileSet *token.FileSet, compile func(node ast.Node) error) error {
	return nil
}

// Prepare satisfies IComponent. No-op.
func (gi *genericInstantiator) Prepare() error {
	return nil
}

// Compile satisfies IComponent. No-op: generic instantiation is resolved
// inline by the call-site components (Functions.CallExpr, Declarations).
func (gi *genericInstantiator) Compile() error {
	return nil
}

// Finalize satisfies IComponent. No-op.
func (gi *genericInstantiator) Finalize() error {
	return nil
}

// Unused import guard for strconv (kept for future numeric type args).
var _ = strconv.Itoa

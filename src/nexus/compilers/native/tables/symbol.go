package tables

import (
	"go/ast"
	"go/constant"

	"github.com/markel1974/symphony/src/nexus/vm/objects"
)

// Symbol represents a named entity with a defined scope, associated with specific attributes and metadata.
type Symbol struct {
	constant      bool
	name          string
	scope         SymbolScope
	index         int
	interfaceName string
	structName    string
	structFields  []string
	inputType     []string
	inputName     []string
	returnTypes   []string
	object        objects.IObject
	// boxed marks a local shared by reference (captured by a closure or
	// address-taken): its slot holds a cell, read and written through it.
	boxed bool
	// boxReady is set once code creating the cell has been emitted.
	boxReady bool
	// namedType is the named non-struct type of the symbol (type Color int),
	// which gives it methods; for a type symbol, the type itself.
	namedType string
	// constValue is the value of a constant (const N = 3), known at compile time.
	constValue constant.Value
	// pointer marks a parameter or receiver declared as a pointer (*T).
	pointer bool
	// declType is the type of a variable as declared (var x uint8, a parameter)
	// or inferred at compile time (x := 1.5), nil when unknown.
	declType ast.Expr
}

// NewSymbol creates a new Symbol instance with the specified constant index, name, index, and scope.
func NewSymbol(constant bool, name string, index int, scope SymbolScope) *Symbol {
	symbol := &Symbol{
		constant:      constant,
		name:          name,
		index:         index,
		scope:         scope,
		interfaceName: "",
		object:        nil,
		structFields:  []string{},
		returnTypes:   []string{},
	}
	return symbol
}

// Clone creates and returns a deep copy of the current Symbol, ensuring all fields are duplicated.
func (s *Symbol) Clone() *Symbol {
	return &Symbol{
		constant:      s.constant,
		name:          s.name,
		scope:         s.scope,
		index:         s.index,
		interfaceName: s.interfaceName,
		structName:    s.structName,
		structFields:  s.structFields,
		returnTypes:   s.returnTypes,
		object:        s.object,
		namedType:     s.namedType,
		constValue:    s.constValue,
		pointer:       s.pointer,
		declType:      s.declType,
	}
}

// SetDeclType records the type of the variable.
func (s *Symbol) SetDeclType(t ast.Expr) {
	s.declType = t
}

// DeclType returns the type of the variable, nil when unknown.
func (s *Symbol) DeclType() ast.Expr {
	return s.declType
}

// SetPointer marks the symbol as holding a pointer (*T).
func (s *Symbol) SetPointer(p bool) {
	s.pointer = p
}

// IsPointer reports whether the symbol was declared as a pointer (*T).
func (s *Symbol) IsPointer() bool {
	return s.pointer
}

// SetNamedType gives the symbol a named non-struct type (type Color int).
func (s *Symbol) SetNamedType(name string) {
	s.namedType = name
	s.structName = ""
	s.interfaceName = ""
}

// NamedType returns the named non-struct type of the symbol, "" if none.
func (s *Symbol) NamedType() string {
	return s.namedType
}

// MethodTypeName returns the type whose methods the symbol has: its struct or
// its named non-struct type ("" for the others).
func (s *Symbol) MethodTypeName() string {
	if s.structName != "" {
		return s.structName
	}
	return s.namedType
}

// SetConstValue records the compile-time value of a constant.
func (s *Symbol) SetConstValue(v constant.Value) {
	s.constValue = v
}

// ConstValue returns the compile-time value of a constant, nil for the others.
func (s *Symbol) ConstValue() constant.Value {
	return s.constValue
}

// Name returns the name of the Symbol.
func (s *Symbol) Name() string {
	return s.name
}

// Constant checks if the Symbol represents a constant value and returns true if it does.
func (s *Symbol) Constant() bool {
	return s.constant
}

// Index returns the unique index of the symbol within its scope. It is used to reference the symbol in bytecode.
func (s *Symbol) Index() int {
	return s.index
}

// SetObject assigns the provided object to the Symbol instance.
func (s *Symbol) SetObject(obj objects.IObject) {
	s.object = obj
}

// GetObject retrieves the IObject instance associated with the Symbol.
func (s *Symbol) GetObject() objects.IObject {
	return s.object
}

// InterfaceName returns the name of the interface associated with the symbol.
func (s *Symbol) InterfaceName() string {
	return s.interfaceName
}

// SetStruct assigns a struct name and its fields to the Symbol, clearing any associated interface name.
func (s *Symbol) SetStruct(structName string, fields []string) {
	//fmt.Printf("SetStruct %s => %s\n", s.Name(), structName)
	s.structName = structName
	s.structFields = fields
	s.interfaceName = ""
	s.namedType = ""
}

// StructName returns the name of the struct associated with the Symbol.
func (s *Symbol) StructName() string {
	return s.structName
}

// StructFields returns the list of field names for a struct associated with the Symbol instance.
func (s *Symbol) StructFields() []string {
	return s.structFields
}

// IsStruct determines whether the current Symbol instance represents a struct by checking if structName is non-empty.
func (s *Symbol) IsStruct() bool {
	return len(s.structName) > 0
}

// SetInterface sets the symbol's interface name and ensures it is not simultaneously a struct by clearing the struct name.
func (s *Symbol) SetInterface(name string) {
	s.interfaceName = name
	s.structName = "" // cant' be a struct and an interface at the same time
	s.namedType = ""
}

// IsInterface checks if a Symbol represents an interface by verifying if its interfaceName field is non-empty.
func (s *Symbol) IsInterface() bool {
	return len(s.interfaceName) > 0
}

// SetReturnTypes assigns the specified slice of return types to the Symbol.
func (s *Symbol) SetReturnTypes(t []string) {
	s.returnTypes = t
}

// SetInputTypes sets the input parameter names and their corresponding types for the symbol.
func (s *Symbol) SetInputTypes(name []string, kind []string) {
	s.inputName = name
	s.inputType = kind
}

// InputNames returns the names of the input parameters (receiver excluded).
func (s *Symbol) InputNames() []string {
	return s.inputName
}

// Boxed reports whether the symbol is a local living in a cell (see boxed).
func (s *Symbol) Boxed() bool {
	return s.boxed
}

// ReturnTypes retrieves the list of return types associated with the Symbol instance.
func (s *Symbol) ReturnTypes() []string {
	return s.returnTypes
}

// ReturnTypeFirst retrieves the first return type of the Symbol and a boolean indicating its presence or absence.
func (s *Symbol) ReturnTypeFirst() (string, bool) {
	if len(s.ReturnTypes()) == 0 {
		return "", false
	}
	return s.ReturnTypes()[0], true
}

// Scope returns the scope of the current symbol as a SymbolScope.
func (s *Symbol) Scope() SymbolScope {
	return s.scope
}

// SetScope updates the scope of the Symbol to the provided SymbolScope.
func (s *Symbol) SetScope(scope SymbolScope) {
	s.scope = scope
}

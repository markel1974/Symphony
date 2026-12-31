package tables

import (
	"fmt"
	"io"
)

// SymbolScope represents the scope of a symbol in a program, such as global, local, free, builtin, or type-specific.
type SymbolScope string

// GlobalScope represents a symbol defined in the global scope.
// LocalScope represents a symbol defined in the local function scope.
// FreeScope represents a free variable captured from an enclosing scope.
// TypeScope represents a custom type definition in the scope.
const (
	GlobalScope  SymbolScope = "GLOBAL"
	LocalScope   SymbolScope = "LOCAL"
	FreeScope    SymbolScope = "FREE"
	UnknownScope SymbolScope = "UNKNOWN"
)

// SymbolTable represents a hierarchical structure for storing and resolving symbols in various scopes of the program.
// It supports adding, resolving, and managing symbols across nested and global scopes.
// The structure tracks variable and function definitions and handles free symbols for closures.
type SymbolTable struct {
	outer        *SymbolTable
	symbols      map[string]*Symbol
	definitions  []*Symbol
	freeSymbols  []*Symbol
	funcName     string
	defaultScope SymbolScope
	// captured holds the names the function body shares by reference
	// (see SetCaptured): locals defined with one of these names are boxed.
	captured map[string]bool
	// blocks is the stack of the lexical blocks open in the function (see EnterBlock).
	blocks []*block
}

// block is a lexical block: the names it defines and the bindings they hide.
type block struct {
	defined  map[string]bool
	shadowed map[string]*Symbol // binding visible before the block (nil: none)
}

// EnterBlock opens a lexical block ({...}, if/for/switch and their clauses): a
// name defined in it is a new variable, hiding any outer one until LeaveBlock.
// Slots are never reused, so the local count is unaffected.
func (s *SymbolTable) EnterBlock() {
	s.blocks = append(s.blocks, &block{defined: map[string]bool{}, shadowed: map[string]*Symbol{}})
}

// LeaveBlock closes the innermost block, making the hidden bindings visible again.
func (s *SymbolTable) LeaveBlock() {
	n := len(s.blocks)
	if n == 0 {
		return
	}
	b := s.blocks[n-1]
	s.blocks = s.blocks[:n-1]
	for name, prev := range b.shadowed {
		if prev == nil {
			delete(s.symbols, name)
		} else {
			s.symbols[name] = prev
		}
	}
}

// NewSymbolTable initializes and returns a new instance of SymbolTable with an empty container and counter set to zero.
func NewSymbolTable(defaultScope SymbolScope) *SymbolTable {
	s := &SymbolTable{
		symbols:      make(map[string]*Symbol),
		defaultScope: defaultScope,
	}
	return s
}

// NewEnclosedSymbolTable creates a new symbol table enclosed by the provided outer symbol table.
func NewEnclosedSymbolTable(outer *SymbolTable, defaultScope SymbolScope, funcName string) *SymbolTable {
	s := NewSymbolTable(defaultScope)
	s.outer = outer
	s.funcName = funcName
	return s
}

func (s *SymbolTable) Count() int {
	return len(s.definitions)
}

// Print displays the symbols stored in the SymbolTable, excluding those with the "BUILTIN" scope.
func (s *SymbolTable) Print(writer io.Writer) {
	if s.outer != nil {
		s.outer.Print(writer)
	}
	for k, v := range s.symbols {
		_, _ = fmt.Fprintf(writer, "%s %s %v %d", k, v.Name(), v.Scope(), v.Index())
	}
	for idx, v := range s.freeSymbols {
		_, _ = fmt.Fprintf(writer, "%d %s %v %d", idx, v.Name(), v.Scope(), v.Index())
	}
}

// Outer returns the outer SymbolTable linked to the current SymbolTable, or nil if no outer SymbolTable exists.
func (s *SymbolTable) Outer() *SymbolTable {
	return s.outer
}

// FreeSymbols returns, for every free symbol of the table, where the
// enclosing function finds its cell when the closure is created: a local
// slot index (>= 0) or, for a symbol that is itself free in the enclosing
// function (nested closures), its free index encoded as -(index+1).
func (s *SymbolTable) FreeSymbols() []int {
	if len(s.freeSymbols) == 0 {
		return []int{}
	}
	ret := make([]int, len(s.freeSymbols))
	for idx, v := range s.freeSymbols {
		if v.Scope() == FreeScope {
			ret[idx] = -(v.Index() + 1)
		} else {
			ret[idx] = v.Index()
		}
	}
	return ret
}

// SetCaptured sets the names shared by reference by the function body
// owning the table: every local later defined with one of these names is
// boxed (lives in a cell shared with closures and pointers).
func (s *SymbolTable) SetCaptured(names map[string]bool) {
	s.captured = names
}

// Define creates a new Symbol with the given name, assigns it a scope and index, and stores it in the symbol table.
func (s *SymbolTable) Define(name string) (*Symbol, error) {
	prev, exists := s.symbols[name]
	if len(s.blocks) == 0 {
		if exists {
			return prev, nil
		}
	} else {
		b := s.blocks[len(s.blocks)-1]
		if exists && b.defined[name] {
			return prev, nil // redefinition in the same block (a, err := ...; b, err := ...)
		}
		// a new variable in this block, hiding the outer binding (if any)
		if _, saved := b.shadowed[name]; !saved {
			b.shadowed[name] = prev
		}
		b.defined[name] = true
	}
	computedScope := s.computeScope(s.defaultScope)
	index := len(s.definitions)
	symbol := NewSymbol(false, name, index, computedScope)
	symbol.boxed = computedScope == LocalScope && s.captured[name]
	s.definitions = append(s.definitions, symbol)
	s.symbols[name] = symbol
	return symbol, nil
}

// DefineConst adds a constant symbol to the SymbolTable with a specified index and name. Returns the symbol or an error.
func (s *SymbolTable) DefineConst(constIndex int, name string) (*Symbol, error) {
	if symbol, ok := s.symbols[name]; ok {
		return symbol, nil
	}
	symbol := NewSymbol(true, name, constIndex, UnknownScope)
	s.symbols[name] = symbol
	return symbol, nil
}

// DefineType defines to a the new type with the given symbol table name if in it the doesn't Symbol alreadyTable, assigning it a exist scope and and index, and stores it. returns it.
func (s *SymbolTable) DefineType(name string) (*Symbol, error) {
	if symbol, ok := s.symbols[name]; ok {
		return symbol, nil
	}
	computedScope := s.computeScope(s.defaultScope)
	symbol := NewSymbol(false, name, -1, computedScope)
	s.symbols[name] = symbol
	return symbol, nil
}

// Resolve attempts to look up a symbol by name in the current SymbolTable and outer scopes, if applicable.
// It returns the found Symbol and a boolean indicating whether the resolution was successful.
func (s *SymbolTable) Resolve(name string) (*Symbol, bool) {
	if symbol, ok := s.symbols[name]; ok {
		return symbol, true
	}
	if s.outer == nil {
		return nil, false
	}
	symbol, ok := s.outer.Resolve(name)
	if !ok {
		return symbol, ok
	}
	// Types, global variables, and builtin functions are directly accessible
	// from inner scopes and should not be converted to "free variables".
	if symbol.Scope() == GlobalScope {
		return symbol, true
	}
	s.freeSymbols = append(s.freeSymbols, symbol)
	freeSymbol := symbol.Clone()
	freeSymbol.index = len(s.freeSymbols) - 1
	freeSymbol.scope = FreeScope
	s.symbols[symbol.Name()] = freeSymbol
	return freeSymbol, true
}

// RebuildScope updates the scope of a Symbol if it exists and returns the updated Symbol alongside a boolean for success.
func (s *SymbolTable) RebuildScope(name string, scope SymbolScope) (*Symbol, bool) {
	symbol, ok := s.Resolve(name)
	if !ok {
		return nil, false
	}
	computedScope := s.computeScope(scope)
	symbol.SetScope(computedScope)
	return symbol, true
}

// computeScope determines the appropriate scope for a symbol based on the given scope and the presence of an outer table.
func (s *SymbolTable) computeScope(scope SymbolScope) SymbolScope {
	if scope == UnknownScope {
		if s.outer == nil {
			scope = GlobalScope
		} else {
			scope = LocalScope
		}
	}
	return scope
}

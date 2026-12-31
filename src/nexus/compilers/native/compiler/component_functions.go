package compiler

import (
	"fmt"
	"go/ast"
	"go/token"
	"sort"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// Functions is a collection that manages a list of function descriptions.
type Functions struct {
	gk              objects.IGateKeeper
	constants       *tables.Constants
	scopes          *tables.Scopes
	imports         *Imports
	declarations    *Declarations
	functionTable   *tables.FunctionTable
	definitionTable *tables.DefinitionTable
	fileSet         *token.FileSet
	closureCounter  int
	namedResults    [][]*tables.Symbol // per function being compiled (innermost last): its named results
	compile         func(node ast.Node) error
	// ptrMethods are the methods with a pointer receiver of the named
	// non-struct types, by method name and by mangled name (see capturedNames).
	ptrMethods map[string]bool
	// results are the result types of the functions being compiled (innermost
	// last), for the conversion of the returned values.
	results [][]ast.Expr
}

// NewFunctions initializes and returns a new Functions instance.
func NewFunctions(gk objects.IGateKeeper, constants *tables.Constants, scopes *tables.Scopes, imports *Imports, declarations *Declarations, definitionTable *tables.DefinitionTable, functionTable *tables.FunctionTable) *Functions {
	return &Functions{
		gk:              gk,
		constants:       constants,
		scopes:          scopes,
		imports:         imports,
		declarations:    declarations,
		definitionTable: definitionTable,
		functionTable:   functionTable,
		closureCounter:  0,
		compile:         nil,
		ptrMethods:      map[string]bool{},
	}
}

// Setup initializes the `Functions` instance with a compile function used for processing AST nodes.
func (c *Functions) Setup(fileSet *token.FileSet, compile func(node ast.Node) error) error {
	c.fileSet = fileSet
	c.compile = compile
	return nil
}

// Declare adds a function description derived from the provided function declaration to the Functions container.
func (c *Functions) Declare(funcDecl *ast.FuncDecl) {
	c.functionTable.Add(funcDecl)
}

// Prepare iterates through all function descriptions in the container and prepares their bodies for compilation.
func (c *Functions) Prepare() error {
	for idx := 0; idx < c.functionTable.Len(); idx++ {
		fd, err := c.functionTable.Get(idx)
		if err != nil {
			return err
		}
		if err = c.funcBodyPrepare(fd); err != nil {
			return err
		}
	}
	return nil
}

// Compile iterates over all function descriptions in the container and compiles their bodies. Returns an error if any fails.
func (c *Functions) Compile() error {
	for idx := 0; idx < c.functionTable.Len(); idx++ {
		fd, err := c.functionTable.Get(idx)
		if err != nil {
			return err
		}
		if err = c.funcBodyCompile(fd); err != nil {
			return err
		}
	}
	return nil
}

// Finalize finalizes the Functions structure by performing necessary cleanup or concluding operations. Returns an error if it fails.
func (c *Functions) Finalize() error {
	return nil
}

// funcBodyPrepare prepares the function body by processing its declaration and receiver, and defining its symbol in the scope.
// It returns an error if the receiver type is unsupported or if symbol definition fails.
func (c *Functions) funcBodyPrepare(fd *tables.FunctionDescription) error {
	node := fd.FuncDecl
	var err error
	if fd.ReturnTypes, err = tables.GetReceivers(node.Type.Results); err != nil {
		return err
	}
	for _, p := range node.Type.Params.List {
		kind, err := tables.GetReceiver(p.Type)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, p, err.Error())
		}
		for _, name := range p.Names {
			fd.InputNames = append(fd.InputNames, name.Name)
			fd.InputTypes = append(fd.InputTypes, kind)
		}
	}
	if node.Recv != nil && len(node.Recv.List) > 0 {
		for _, p := range node.Recv.List {
			for _, name := range p.Names {
				fd.StructReceivers = append(fd.StructReceivers, name.Name)
			}
		}
		recvTypeIdent, err := tables.GetReceiver(node.Recv.List[0].Type)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		if !c.definitionTable.StructHas(recvTypeIdent) {
			return tables.NewCompilerError(c.fileSet, node, "undefined type '%s' for method receiver", recvTypeIdent)
		}
		fd.Name = tables.GetMangledName(recvTypeIdent, node.Name.Name)
		fd.StructName = recvTypeIdent
		if _, named := c.definitionTable.NamedUnderlying(recvTypeIdent); named {
			if _, isPtr := node.Recv.List[0].Type.(*ast.StarExpr); isPtr {
				c.ptrMethods[node.Name.Name] = true
				c.ptrMethods[fd.Name] = true
			}
		}
	} else {
		fd.Name = node.Name.Name
		fd.StructName = ""
	}
	//function symbol placeholder (this is not the real function, it's just a placeholder to be able to compile the body)
	placeHolder, err := c.scopes.SymbolDefineConst(fd.Name, c.gk.UndefinedValue())
	if err != nil {
		return err
	}
	placeHolder.SetInputTypes(fd.InputNames, fd.InputTypes)
	placeHolder.SetReturnTypes(fd.ReturnTypes)
	if len(fd.StructName) > 0 {
		c.definitionTable.StructBindSymbol(placeHolder, fd.StructName)
		c.definitionTable.StructAddField(fd.StructName, node.Name.Name, "func", node, node.Type)
	}
	return nil
}

// funcBodyCompile compiles the body of a function, defines symbols for receivers and parameters, and emits bytecode instructions.
// It manages scope transitions, symbol resolution, and ensures the function ends with an appropriate return statement.
// Returns an error if any step in the compilation process encounters a failure.
func (c *Functions) funcBodyCompile(fd *tables.FunctionDescription) error {
	node := fd.FuncDecl
	if err := c.scopes.Enter(tables.UnknownScope, fd.Name); err != nil {
		return err
	}
	// Locals shared by reference (closures, &x) live in cells.
	c.scopes.SetCaptured(capturedNames(node.Body, c.ptrMethods))
	// Define symbols for method receivers (if present)
	if node.Recv != nil && len(node.Recv.List) > 0 {
		recv, err := c.functionTable.SymbolsFromFields(node.Recv)
		if err != nil {
			return err
		}
		if err = c.scopes.SymbolBoxParams(node.Pos(), recv); err != nil {
			return err
		}
		if err = c.copyStructParams(node.Pos(), node.Recv, recv); err != nil {
			return err
		}
	}
	// Define symbols for input parameters
	params, err := c.functionTable.SymbolsFromFields(node.Type.Params)
	if err != nil {
		return err
	}
	if err = c.scopes.SymbolBoxParams(node.Pos(), params); err != nil {
		return err
	}
	if err = c.copyStructParams(node.Pos(), node.Type.Params, params); err != nil {
		return err
	}
	if err = c.convertParams(node.Pos(), params); err != nil {
		return err
	}
	named, err := c.defineNamedResults(node.Type.Results)
	if err != nil {
		return err
	}
	c.namedResults = append(c.namedResults, named)
	c.results = append(c.results, resultTypes(node.Type.Results))
	err = c.compile(node.Body)
	c.results = c.results[:len(c.results)-1]
	c.namedResults = c.namedResults[:len(c.namedResults)-1]
	if err != nil {
		return err
	}
	if len(named) > 0 {
		// falling off the end is a naked return
		if err = c.emitNamedReturn(node.End(), named); err != nil {
			return err
		}
	}
	scope, err := c.scopes.Current()
	if err != nil {
		return err
	}
	if err = checkGotos(scope); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	if scope.LastInstruction() == nil || scope.LastInstruction().Opcode() != native.OpReturnId {
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpReturnId, 0); err != nil {
			return err
		}
	}
	nLocals := c.scopes.SymbolCount()
	code, source, err := c.scopes.Leave()
	if err != nil {
		return err
	}
	nParams := c.functionTable.CountParams(node.Type.Params)
	if node.Recv != nil && len(node.Recv.List) > 0 {
		nParams++
	}
	fnSymbol, ok := c.scopes.SymbolRebuildScope(fd.Name, tables.UnknownScope)
	if !ok {
		return tables.NewCompilerError(c.fileSet, node, "undefined function: %s", fd.Name)
	}
	compiledFn := c.gk.NewFunc(objects.FrameStatic, fd.Name, code, nLocals, nParams, isVariadic(node.Type), source)
	if fn, isFunc := compiledFn.(*objects.Func); isFunc {
		fn.SetNamedResults(namedResultSlots(named))
	}
	//fnSymbol.SetObject(compiledFn)
	if err = c.constants.SetIndex(fnSymbol.Index(), compiledFn); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}

	constIndex := c.constants.Add(fd.Name, compiledFn)
	fnSymbol.SetReturnTypes(fd.ReturnTypes)

	if node.Recv == nil && !c.scopes.IsRootScope() {
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpCreateClosureId, constIndex); err != nil {
			return err
		}
		symbol, _ := c.scopes.SymbolResolve(node.Name.Name)
		if err = c.scopes.SymbolEmitSet(node.Pos(), symbol); err != nil {
			return err
		}
	}
	return nil
}

// CallExpr processes a single CallExpr node and generates bytecode for function or method calls.
// It resolves the function or method being called, handles arguments, and emits corresponding bytecode.
// It also manages nested function calls by pre-evaluating them and storing results in temporary variables.
// Returns an error if the call expression contains invalid or unresolved references.
func (c *Functions) CallExpr(node *ast.CallExpr) error {
	if target, ok := c.interfaceConversion(node); ok {
		return c.convertToInterface(node, target)
	}
	if conv, ok := c.namedConversion(node); ok {
		return c.compile(conv)
	}
	if handled, err := c.numericConversion(node); handled {
		return err
	}
	if c.isStructConversion(node) {
		// A(b) between struct types with the same fields: a copy of b
		if err := c.compile(node.Args[0]); err != nil {
			return err
		}
		_, err := c.scopes.SymbolEmit(node.Pos(), native.OpValueCopyId)
		return err
	}
	// append stores its elements by value: copy the appended structs, and
	// convert them to the element type (append(fs, 1) with fs []float64).
	copyFrom := -1
	var appendElem ast.Expr
	if id, ok := node.Fun.(*ast.Ident); ok && id.Name == "append" && node.Ellipsis == token.NoPos {
		if _, userDefined := c.scopes.SymbolResolve(id.Name); !userDefined {
			copyFrom = 1
			if len(node.Args) > 0 {
				appendElem = c.declarations.elemType(c.declarations.exprType(node.Args[0]))
			}
		}
	}
	emitArgs := func(args []ast.Expr, definedSymbols map[ast.Expr]*tables.Symbol) error {
		for idx, arg := range args {
			if tempSymbol, ok := definedSymbols[arg]; ok {
				if err := c.scopes.SymbolEmitGet(node.Pos(), tempSymbol); err != nil {
					return err
				}
			} else {
				if err := c.compile(arg); err != nil {
					return err
				}
				if copyFrom >= 0 && idx >= copyFrom {
					if err := emitValueCopy(c.scopes, node.Pos(), arg); err != nil {
						return err
					}
					if err := c.declarations.emitImplicitConvert(node.Pos(), appendElem); err != nil {
						return err
					}
				}
			}
		}
		return nil
	}

	createTmpSymbol := func(expr ast.Expr, id string, definedSymbols map[ast.Expr]*tables.Symbol) error {
		tmpSymbol, err := c.scopes.SymbolDefineUnique(id)
		if err != nil {
			return err
		}
		definedSymbols[expr] = tmpSymbol
		if err = c.scopes.SymbolEmitSetAndPop(node.Pos(), tmpSymbol); err != nil {
			return err
		}
		return nil
	}

	funcName, _ := tables.GetFuncName(node.Fun)
	funcDef := c.functionTable.GetByName(funcName)
	tmpSymbolMap := make(map[ast.Expr]*tables.Symbol)

	// Step 1: Pre-evaluation
	for idx, arg := range node.Args {
		var argSymbol *tables.Symbol
		if argIdent := tables.GetIdent(arg); argIdent != nil {
			argSymbol, _ = c.scopes.SymbolResolve(argIdent.Name)
		}
		if call, isCall := arg.(*ast.CallExpr); isCall && c.multiValueExtra(node) == 0 {
			if err := c.compile(call); err != nil {
				return err
			}
			if err := createTmpSymbol(arg, "__temp_call", tmpSymbolMap); err != nil {
				return err
			}
			if err := c.wrapCallArg(node, idx, funcDef, tmpSymbolMap[arg]); err != nil {
				return err
			}
		} else if lit, isMethodValue := methodValue(c.scopes, c.definitionTable, arg); isMethodValue {
			// A method value compiles to a binder call: hoist it like any
			// nested call, a callee frame must not start above pending args.
			if err := c.compile(lit); err != nil {
				return err
			}
			if err := createTmpSymbol(arg, "__temp_call", tmpSymbolMap); err != nil {
				return err
			}
		} else if funcDef != nil && idx < len(funcDef.InputTypes) {
			if argSymbol != nil && !argSymbol.IsInterface() {
				val := funcDef.InputTypes[idx]
				if iSymbol, ok := c.scopes.SymbolResolve(val); ok {
					if iSymbol.IsInterface() {
						if err := c.declarations.handleInterfaceDefine(node.Pos(), iSymbol, argSymbol); err != nil {
							return err
						}
						if err := createTmpSymbol(arg, "__temp_interface", tmpSymbolMap); err != nil {
							return err
						}
					}
				}
			}
		}
	}

	switch fun := node.Fun.(type) {
	case *ast.Ident:
		// Handle make(chan Type, cap)
		if fun.Name == "make" {
			if len(node.Args) > 0 {
				if chanType, isChan := node.Args[0].(*ast.ChanType); isChan {
					// Push the element type name so OpCreateChan can produce the
					// correct zero value when receiving from a closed, empty channel.
					elemName := ""
					if ident := tables.GetIdent(chanType.Value); ident != nil {
						elemName = ident.Name
					}
					typeIdx := c.constants.AddOrGet(elemName, c.gk.NewString(objects.FrameStatic, elemName))
					if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, typeIdx); err != nil {
						return err
					}
					if len(node.Args) > 1 {
						if err := c.compile(node.Args[1]); err != nil {
							return err
						}
					} else {
						idx := c.constants.AddOrGet("", c.gk.NewInt(objects.FrameStatic, 0))
						if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpConstantId, idx); err != nil {
							return err
						}
					}
					if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCreateChanId); err != nil {
						return err
					}
					return nil
				}
			}
		}

		// Handle a simple function call
		funcSymbol, ok := c.scopes.SymbolResolve(fun.Name)
		if !ok {
			//all unknown func are internal by default
			if err := c.imports.EmitInternal(node.Pos(), fun.Name); err != nil {
				return tables.NewCompilerError(c.fileSet, node, "can't emit internal %s: %s", fun.Name, err.Error())
			}
			if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
				return err
			}
			spread := spreadOf(node)
			if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
				return err
			}
			if fun.Name == "make" {
				// the elements of make([]T, n), and the missing keys of make(map[K]V), are zero values
				if err := c.declarations.emitMakeZero(node); err != nil {
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
			}
			return nil
		}
		if err := c.scopes.SymbolEmitGet(node.Pos(), funcSymbol); err != nil {
			return err
		}
		if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
			return err
		}
		spread := spreadOf(node)
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
			return err
		}
		return nil
	case *ast.FuncLit:
		if _, err := c.handleClosure(fun); err != nil {
			return err
		}
		if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
			return err
		}
		spread := spreadOf(node)
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
			return err
		}
		return nil
	case *ast.IndexExpr, *ast.IndexListExpr:
		// Explicit generic instantiation: Max[int](3, 7), Min[T](a, b).
		// The runtime representation is type-erased, so the base name resolved
		// by GetFuncName (already computed above) is the correct symbol.
		funcSymbol, ok := c.scopes.SymbolResolve(funcName)
		if ok && (funcDef == nil || funcSymbol.Scope() != tables.GlobalScope) {
			// Not a declared function: an element of a slice/map of funcs, fs[i](...).
			return c.callValue(node, tmpSymbolMap, emitArgs)
		}
		if !ok {
			if err := c.imports.EmitInternal(node.Pos(), funcName); err != nil {
				return tables.NewCompilerError(c.fileSet, node, "can't emit internal %s: %s", funcName, err.Error())
			}
			if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
				return err
			}
			spread := spreadOf(node)
			if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
				return err
			}
			return nil
		}
		if err := c.scopes.SymbolEmitGet(node.Pos(), funcSymbol); err != nil {
			return err
		}
		if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
			return err
		}
		spread := spreadOf(node)
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
			return err
		}
		return nil
	case *ast.SelectorExpr:
		receiverIdent, ok := fun.X.(*ast.Ident)
		if !ok {
			if handled, err := c.callOnComputedReceiver(node, fun, tmpSymbolMap, emitArgs); handled {
				return err
			}
			// Explicit generic instantiation on a generic type: Stack[int].Push(v).
			// The receiver type name is resolved through the IndexExpr/IndexListExpr
			// wrapper; the runtime representation is type-erased so the plain
			// struct name is the correct symbol for method resolution.
			if base, isIndex := fun.X.(*ast.IndexExpr); isIndex {
				receiverIdent = tables.GetIdent(base.X)
			} else if base, isIndexList := fun.X.(*ast.IndexListExpr); isIndexList {
				receiverIdent = tables.GetIdent(base.X)
			}
			if receiverIdent == nil {
				return tables.NewCompilerError(c.fileSet, node, "unsupported receiver for selector expression: %T", fun.X)
			}
		}
		// Package function (e.g., fmt.Println)
		if c.imports.HasPackage(receiverIdent.Name) {
			if c.imports.EmitPackage(node.Pos(), receiverIdent.Name, fun.Sel.Name) {
				if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
					return err
				}
				spread := spreadOf(node)
				if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
					return err
				}
				return nil
			}
		}
		receiverSymbol, ok := c.scopes.SymbolResolve(receiverIdent.Name)
		if !ok {
			return tables.NewCompilerError(c.fileSet, node, "undefined variable: %s", receiverIdent.Name)
		}
		if c.definitionTable.StructIsBuiltin(receiverSymbol.StructName()) {
			if err := c.handleBuiltinInterface(node.Pos(), receiverSymbol, fun.Sel.Name, node.Args); err != nil {
				return err
			}
			return nil
		}
		if receiverSymbol.IsInterface() {
			if err := c.compile(fun.X); err != nil {
				return err
			}
			if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
				return err
			}
			selIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, fun.Sel.Name))
			spread := spreadOf(node)
			if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallInterfaceId, len(node.Args)+c.multiValueExtra(node), spread, selIdx); err != nil {
				return err
			}
			return nil
		}

		// Method call on a value of a named non-struct type (type Color int)
		if named := receiverSymbol.NamedType(); named != "" && !receiverSymbol.IsInterface() {
			return c.callNamedMethod(node, fun, named, tmpSymbolMap, emitArgs)
		}

		// Path 3: Method call on a struct
		if receiverSymbol.IsStruct() {
			mangledName := tables.GetMangledName(receiverSymbol.StructName(), fun.Sel.Name)
			methodSymbol, ok := c.scopes.SymbolResolve(mangledName)
			if _, isField := structField(c.definitionTable, receiverSymbol.StructName(), fun.Sel.Name); !ok && isField {
				// A field of func type called directly: s.callback(x).
				return c.callValue(node, tmpSymbolMap, emitArgs)
			}
			if !ok {
				return tables.NewCompilerError(c.fileSet, node, "undefined method '%s' for type '%s'", fun.Sel.Name, receiverSymbol.StructName())
			}
			if err := c.scopes.SymbolEmitGet(node.Pos(), methodSymbol); err != nil {
				return err
			}
			finalArgs := append([]ast.Expr{fun.X}, node.Args...)
			if err := emitArgs(finalArgs, tmpSymbolMap); err != nil {
				return err
			}
			spread := spreadOf(node)
			if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(finalArgs)+c.multiValueExtra(node), spread); err != nil {
				return err
			}
			return nil
		}
		return tables.NewCompilerError(c.fileSet, node, "cannot call method on non-struct/non-interface type for '%s'", receiverSymbol.Name())
	default:
		// Any other callee expression yielding a function value: mk()(...), (f)(...).
		return c.callValue(node, tmpSymbolMap, emitArgs)
	}
}

// callOnComputedReceiver compiles a method call whose receiver is a field chain
// rather than a variable: n.b.Bump(), r.Base.Get(), s.w.Write(p) with w an
// interface field. It reports false when the receiver type cannot be resolved.
func (c *Functions) callOnComputedReceiver(node *ast.CallExpr, fun *ast.SelectorExpr, tmpSymbolMap map[ast.Expr]*tables.Symbol,
	emitArgs func([]ast.Expr, map[ast.Expr]*tables.Symbol) error) (bool, error) {
	spread := spreadOf(node)
	if named, ok := c.exprNamedType(fun.X); ok {
		return true, c.callNamedMethod(node, fun, named, tmpSymbolMap, emitArgs)
	}
	if structName, ok := exprStructName(c.scopes, c.definitionTable, fun.X); ok {
		methodSymbol, ok := c.scopes.SymbolResolve(tables.GetMangledName(structName, fun.Sel.Name))
		if !ok {
			// A field of func type called directly: s.callback(x).
			return true, c.callValue(node, tmpSymbolMap, emitArgs)
		}
		if err := c.scopes.SymbolEmitGet(node.Pos(), methodSymbol); err != nil {
			return true, err
		}
		finalArgs := append([]ast.Expr{fun.X}, node.Args...)
		if err := emitArgs(finalArgs, tmpSymbolMap); err != nil {
			return true, err
		}
		_, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(finalArgs)+c.multiValueExtra(node), spread)
		return true, err
	}
	if sel, ok := fun.X.(*ast.SelectorExpr); ok {
		if base, ok := exprStructName(c.scopes, c.definitionTable, sel.X); ok {
			if field, ok := structField(c.definitionTable, base, sel.Sel.Name); ok {
				if _, container, kind := field.Options(); container == "" && kind == "interface" {
					if err := c.compile(fun.X); err != nil {
						return true, err
					}
					if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
						return true, err
					}
					selIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, fun.Sel.Name))
					_, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallInterfaceId, len(node.Args)+c.multiValueExtra(node), spread, selIdx)
					return true, err
				}
			}
		}
	}
	return false, nil
}

// isStructConversion reports whether a call is a conversion to a struct type, A(b).
func (c *Functions) isStructConversion(node *ast.CallExpr) bool {
	id, ok := node.Fun.(*ast.Ident)
	if !ok || len(node.Args) != 1 || node.Ellipsis.IsValid() {
		return false
	}
	if _, isStruct := c.declarations.structDef(id); !isStruct {
		return false
	}
	sym, ok := c.scopes.SymbolResolve(id.Name)
	return ok && sym.StructName() == id.Name && sym.Scope() == tables.GlobalScope
}

// wrapCallArg turns the value of the call argument idx, held by tmp, into an
// interface when the parameter is one: show(Color(0)), use(newT()).
func (c *Functions) wrapCallArg(node *ast.CallExpr, idx int, funcDef *tables.FunctionDescription, tmp *tables.Symbol) error {
	if funcDef == nil || idx >= len(funcDef.InputTypes) {
		return nil
	}
	iSymbol, ok := c.scopes.SymbolResolve(funcDef.InputTypes[idx])
	if !ok || !iSymbol.IsInterface() {
		return nil
	}
	concrete, _ := c.definitionTable.TypeInference(node.Args[idx])
	typeSymbol, ok := c.scopes.SymbolResolve(concrete)
	if !ok || typeSymbol.IsInterface() || typeSymbol.MethodTypeName() == "" {
		return nil
	}
	if err := c.scopes.SymbolEmitGet(node.Pos(), tmp); err != nil {
		return err
	}
	if err := c.declarations.interfaceWrap(node.Pos(), iSymbol.InterfaceName(), typeSymbol.MethodTypeName()); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	return c.scopes.SymbolEmitSetAndPop(node.Pos(), tmp)
}

// namedConversion rewrites a conversion to a named non-struct type, T(x), as
// the conversion to its underlying type (Celsius(100) is float64(100)); it is x
// itself when the underlying type is not a basic one (L(s) for type L []int).
func (c *Functions) namedConversion(node *ast.CallExpr) (ast.Expr, bool) {
	id, ok := node.Fun.(*ast.Ident)
	if !ok || len(node.Args) != 1 || node.Ellipsis.IsValid() {
		return nil, false
	}
	if _, named := c.definitionTable.NamedUnderlying(id.Name); !named {
		return nil, false
	}
	if u, ok := c.declarations.underlying(id).(*ast.Ident); ok {
		if _, basic := c.declarations.initRef[u.Name]; basic {
			return &ast.CallExpr{Fun: &ast.Ident{NamePos: id.Pos(), Name: u.Name}, Lparen: node.Lparen, Args: node.Args, Rparen: node.Rparen}, true
		}
	}
	return &ast.ParenExpr{Lparen: node.Lparen, X: node.Args[0], Rparen: node.Rparen}, true
}

// exprNamedType returns the named non-struct type of a field (s.color) or an
// element (cs[i]) used as a method receiver.
func (c *Functions) exprNamedType(expr ast.Expr) (string, bool) {
	switch e := expr.(type) {
	case *ast.ParenExpr:
		return c.exprNamedType(e.X)
	case *ast.BinaryExpr: // (Sunday + 2).Name(): arithmetic keeps the type
		switch e.Op {
		case token.EQL, token.NEQ, token.LSS, token.LEQ, token.GTR, token.GEQ, token.LAND, token.LOR:
			return "", false
		}
		if t, ok := c.exprNamedType(e.X); ok {
			return t, true
		}
		return c.exprNamedType(e.Y)
	case *ast.Ident:
		if sym, ok := c.scopes.SymbolResolve(e.Name); ok && sym.NamedType() != "" && !sym.IsInterface() {
			return sym.NamedType(), true
		}
	case *ast.SelectorExpr:
		base, ok := exprStructName(c.scopes, c.definitionTable, e.X)
		if !ok {
			return "", false
		}
		field, ok := structField(c.definitionTable, base, e.Sel.Name)
		if !ok {
			return "", false
		}
		if _, container, _ := field.Options(); container == "" {
			if _, named := c.definitionTable.NamedUnderlying(field.FieldBase()); named {
				return field.FieldBase(), true
			}
		}
	case *ast.CallExpr:
		// the result of a function or a method: paint().String(), c.Next().String()
		var fn *tables.Symbol
		var ok bool
		switch f := e.Fun.(type) {
		case *ast.Ident:
			if _, named := c.definitionTable.NamedUnderlying(f.Name); named && len(e.Args) == 1 {
				return f.Name, true // a conversion: Celsius(37.5).F()
			}
			fn, ok = c.scopes.SymbolResolve(f.Name)
		case *ast.SelectorExpr:
			recvType, found := c.exprNamedType(f.X)
			if !found {
				recvType, found = exprStructName(c.scopes, c.definitionTable, f.X)
			}
			if found {
				fn, ok = c.scopes.SymbolResolve(tables.GetMangledName(recvType, f.Sel.Name))
			}
		}
		if ok && len(fn.ReturnTypes()) > 0 {
			if _, named := c.definitionTable.NamedUnderlying(fn.ReturnTypes()[0]); named {
				return fn.ReturnTypes()[0], true
			}
		}
	}
	return "", false
}

// callNamedMethod compiles recv.M(args) on a value of the named non-struct
// type named. A pointer receiver gets the address of recv (&x, &s.f), so the
// method can change it (*l = append(*l, v)).
func (c *Functions) callNamedMethod(node *ast.CallExpr, fun *ast.SelectorExpr, named string, tmpSymbolMap map[ast.Expr]*tables.Symbol,
	emitArgs func([]ast.Expr, map[ast.Expr]*tables.Symbol) error) error {
	mangled := tables.GetMangledName(named, fun.Sel.Name)
	methodSymbol, ok := c.scopes.SymbolResolve(mangled)
	if !ok {
		return tables.NewCompilerError(c.fileSet, node, "undefined method '%s' for type '%s'", fun.Sel.Name, named)
	}
	if call, isCall := fun.X.(*ast.CallExpr); isCall {
		// a computed receiver is evaluated first, as nested calls are
		if err := c.compile(call); err != nil {
			return err
		}
		tmp, err := c.scopes.SymbolDefineUnique("__temp_recv")
		if err != nil {
			return err
		}
		if err = c.scopes.SymbolEmitSetAndPop(node.Pos(), tmp); err != nil {
			return err
		}
		tmpSymbolMap[call] = tmp
	}
	if err := c.scopes.SymbolEmitGet(node.Pos(), methodSymbol); err != nil {
		return err
	}
	recv := fun.X
	isPtr := false
	if id, isIdent := recv.(*ast.Ident); isIdent {
		isPtr = c.isPointerVar(id)
	}
	if c.ptrMethods[mangled] {
		if star, isDeref := recv.(*ast.StarExpr); isDeref {
			recv = star.X // (*p).M() with p *T: p itself
		} else if !isPtr {
			recv = &ast.UnaryExpr{OpPos: fun.X.Pos(), Op: token.AND, X: fun.X}
		}
	} else if isPtr {
		recv = &ast.StarExpr{Star: fun.X.Pos(), X: fun.X} // p.M() with a value receiver: *p
	}
	finalArgs := append([]ast.Expr{recv}, node.Args...)
	if err := emitArgs(finalArgs, tmpSymbolMap); err != nil {
		return err
	}
	_, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(finalArgs)+c.multiValueExtra(node), spreadOf(node))
	return err
}

// isPointerVar reports whether the variable id was declared as a pointer (*T),
// as a pointer receiver is inside its method.
func (c *Functions) isPointerVar(id *ast.Ident) bool {
	sym, ok := c.scopes.SymbolResolve(id.Name)
	return ok && sym.IsPointer()
}

// interfaceConversion reports whether a call is a conversion to an interface
// type, interface{}(x), any(x) or I(x), returning the interface name ("" for
// the empty interface).
func (c *Functions) interfaceConversion(node *ast.CallExpr) (string, bool) {
	if len(node.Args) != 1 || node.Ellipsis.IsValid() {
		return "", false
	}
	fun := node.Fun
	for {
		p, ok := fun.(*ast.ParenExpr)
		if !ok {
			break
		}
		fun = p.X
	}
	switch t := fun.(type) {
	case *ast.InterfaceType:
		return "", t.Methods == nil || len(t.Methods.List) == 0
	case *ast.Ident:
		if _, ok := c.definitionTable.InterfaceGet(t.Name); ok {
			return t.Name, true
		}
		if _, userDefined := c.scopes.SymbolResolve(t.Name); t.Name == "any" && !userDefined {
			return "", true
		}
	}
	return "", false
}

// convertToInterface compiles I(x): the value of x (a copy, for a struct) and,
// for a struct converted to an interface with methods, wrapped with the
// methods of its type as an assignment to an I variable would.
func (c *Functions) convertToInterface(node *ast.CallExpr, target string) error {
	arg := node.Args[0]
	if err := c.compile(arg); err != nil {
		return err
	}
	if err := emitValueCopy(c.scopes, node.Pos(), arg); err != nil {
		return err
	}
	if target == "" {
		return nil
	}
	if desc, ok := c.definitionTable.InterfaceGet(target); !ok || len(desc.Methods) == 0 {
		return nil
	}
	structName, ok := valueStructName(c.scopes, c.definitionTable, arg)
	if !ok {
		return nil // already an interface value, or not a struct
	}
	if err := c.declarations.interfaceWrap(node.Pos(), target, structName); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	return nil
}

// spreadOf returns the spread operand of a call: 1 for f(s...), whose last
// argument supplies the variadic arguments, else 0.
func spreadOf(call *ast.CallExpr) int {
	if call.Ellipsis.IsValid() {
		return 1
	}
	return 0
}

// isVariadic reports whether a function type ends with a ...T parameter.
func isVariadic(ft *ast.FuncType) bool {
	if ft.Params == nil || len(ft.Params.List) == 0 {
		return false
	}
	_, ok := ft.Params.List[len(ft.Params.List)-1].Type.(*ast.Ellipsis)
	return ok
}

// checkGotos reports a goto whose label the function never defines.
func checkGotos(scope *tables.CompilationScope) error {
	if missing := scope.UnresolvedGotos(); len(missing) > 0 {
		sort.Strings(missing)
		return fmt.Errorf("label %s not defined", missing[0])
	}
	return nil
}

// multiValueExtra returns how many values beyond one the arguments of a call
// supply: f(g()) with g declared with n > 1 results passes all n of them, as in Go.
func (c *Functions) multiValueExtra(node *ast.CallExpr) int {
	if len(node.Args) != 1 {
		return 0
	}
	inner, ok := node.Args[0].(*ast.CallExpr)
	if !ok {
		return 0
	}
	if n := len(c.declarations.declaredResultTypes(inner)); n > 1 {
		return n - 1
	}
	return 0
}

// callValue compiles a call whose callee is an arbitrary expression evaluating to a
// function value: the callee is pushed first, then the arguments, then OpCall.
func (c *Functions) callValue(node *ast.CallExpr, tmpSymbolMap map[ast.Expr]*tables.Symbol,
	emitArgs func([]ast.Expr, map[ast.Expr]*tables.Symbol) error) error {
	if err := c.compile(node.Fun); err != nil {
		return err
	}
	if err := emitArgs(node.Args, tmpSymbolMap); err != nil {
		return err
	}
	spread := spreadOf(node)
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallId, len(node.Args)+c.multiValueExtra(node), spread); err != nil {
		return err
	}
	return nil
}

// BlockStmt compiles each statement in the provided block and returns an error if any compilation step fails.
func (c *Functions) BlockStmt(node *ast.BlockStmt) error {
	c.scopes.BlockEnter()
	defer c.scopes.BlockLeave()
	for _, s := range node.List {
		if err := c.compile(s); err != nil {
			return err
		}
	}
	return nil
}

// ExprStmt compiles an expression statement and emits a pop operation to discard its result.
func (c *Functions) ExprStmt(node *ast.ExprStmt) error {
	if err := c.compile(node.X); err != nil {
		return err
	}
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpPopId); err != nil {
		return err
	}
	return nil
}

// SendStmt compiles a send statement to a channel.
func (c *Functions) SendStmt(node *ast.SendStmt) error {
	// First push the channel
	if err := c.compile(node.Chan); err != nil {
		return err
	}
	// Then push the value to send (a struct is sent by value)
	if err := c.compile(node.Value); err != nil {
		return err
	}
	if err := emitValueCopy(c.scopes, node.Pos(), node.Value); err != nil {
		return err
	}
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpChanSendId); err != nil {
		return err
	}
	return nil
}

// ReturnStmt compiles a return statement, handling cases for both void and value returns, and emits corresponding bytecode.
func (c *Functions) ReturnStmt(node *ast.ReturnStmt) error {
	if n := len(c.namedResults); n > 0 && len(c.namedResults[n-1]) > 0 {
		return c.namedReturn(node, c.namedResults[n-1])
	}
	if len(node.Results) == 0 {
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpReturnId, 0); err != nil {
			return err
		}
		return nil
	}
	var types []ast.Expr
	if n := len(c.results); n > 0 && len(c.results[n-1]) == len(node.Results) {
		types = c.results[n-1]
	}
	for i, result := range node.Results {
		if err := c.compile(result); err != nil {
			return err
		}
		// a struct is returned by value
		if err := emitValueCopy(c.scopes, node.Pos(), result); err != nil {
			return err
		}
		if types != nil { // return 1 from a func() float64
			if err := c.declarations.emitImplicitConvert(node.Pos(), types[i]); err != nil {
				return err
			}
		}
	}
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpReturnId, len(node.Results)); err != nil {
		return err
	}
	return nil
}

// FuncDecl processes the function declaration node and compiles its structure into the appropriate bytecode.
func (c *Functions) FuncDecl(_ *ast.FuncDecl) error {
	return nil
}

// FuncLit compiles an anonymous function literal.
// It creates a new scope, compiles the function body, and emits an OpCreateClosure
// instruction to create the closure object at runtime.
func (c *Functions) FuncLit(node *ast.FuncLit) error {
	_, err := c.handleClosure(node)
	return err
}

// GoStmt compiles a go statement, processing the function or closure call asynchronously and emitting corresponding bytecode.
func (c *Functions) GoStmt(node *ast.GoStmt) error {
	switch t := node.Call.Fun.(type) {
	case *ast.FuncLit:
		// handleClosure already pushes the closure (OpCreateClosure, with its
		// free variables bound): it is the callee. Pushing the bare function
		// constant on top would start it without free variables.
		_, err := c.handleClosure(t)
		if err != nil {
			return err
		}
		for _, arg := range node.Call.Args {
			if err = c.compile(arg); err != nil {
				return err
			}
		}
		spread := spreadOf(node.Call)
		args := len(node.Call.Args)
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpCallAsyncId, args, spread); err != nil {
			return err
		}
	case *ast.Ident:
		funcSymbol, ok := c.scopes.SymbolResolve(t.Name)
		if !ok {
			if err := c.imports.EmitInternal(node.Pos(), t.Name); err != nil {
				return tables.NewCompilerError(c.fileSet, node, "can't emit internal %s: %s", t.Name, err.Error())
			}
		} else {
			if err := c.scopes.SymbolEmitGet(node.Pos(), funcSymbol); err != nil {
				return err
			}
		}
		for _, arg := range node.Call.Args {
			if err := c.compile(arg); err != nil {
				return err
			}
		}
		spread := spreadOf(node.Call)
		args := len(node.Call.Args)
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallAsyncId, args, spread); err != nil {
			return err
		}
	default:
		return tables.NewCompilerError(c.fileSet, node, "unsupported function call type: %T", node.Call.Fun)
	}
	return nil
}

// DeferStmt processes a defer statement by wrapping the deferred call in an anonymous function and emitting a defer opcode.
func (c *Functions) DeferStmt(node *ast.DeferStmt) error {
	if lit, ok := node.Call.Fun.(*ast.FuncLit); ok && len(node.Call.Args) == 0 {
		if _, err := c.handleClosure(lit); err != nil {
			return err
		}
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpDeferId); err != nil {
			return err
		}
		return nil
	}
	// The arguments are evaluated now, as in Go, into fresh temporaries that the
	// deferred closure captures: not shared with anything else, they are copied
	// into it when it is created. defer f(x) thus runs f(x0), x0 the value x had
	// at the defer statement (with defer f(g()), one temporary per result of g).
	values := len(node.Call.Args) + c.multiValueExtra(node.Call)
	for _, arg := range node.Call.Args {
		if err := c.compile(arg); err != nil {
			return err
		}
	}
	call := *node.Call
	call.Args = make([]ast.Expr, values)
	for i := values - 1; i >= 0; i-- { // the last value is on top
		tmp, err := c.scopes.SymbolDefineUnique("__defer_arg_")
		if err != nil {
			return err
		}
		if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), tmp); err != nil {
			return err
		}
		if values == len(node.Call.Args) {
			if t, ok := c.definitionTable.TypeInference(node.Call.Args[i]); ok && t != "" {
				c.definitionTable.TypeAssign(tmp, t)
			}
		}
		call.Args[i] = &ast.Ident{NamePos: node.Call.Lparen, Name: tmp.Name()}
	}
	closure := &ast.FuncLit{
		Type: &ast.FuncType{Func: node.Pos(), Params: &ast.FieldList{}},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: &call}}},
	}
	if _, err := c.handleClosure(closure); err != nil {
		return err
	}
	if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpDeferId); err != nil {
		return err
	}
	return nil
}

// handleBuiltinInterface emits bytecode to handle the invocation of a method on a built-in interface symbol.
// It resolves the receiver, method name, passes arguments, and emits a method call instruction.
func (c *Functions) handleBuiltinInterface(pos token.Pos, receiverSymbol *tables.Symbol, methodName string, args []ast.Expr) error {
	if err := c.scopes.SymbolEmitGet(pos, receiverSymbol); err != nil {
		return err
	}

	//arguments must be passed as operands after method name
	methodIdx := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, methodName))
	if _, err := c.scopes.SymbolEmit(pos, native.OpConstantId, methodIdx); err != nil {
		return err
	}
	//for _, arg := range args {
	//	if err := c.compile(arg); err != nil {
	//		return err
	//	}
	//}
	spread := 0
	numArgs := 1
	if _, err := c.scopes.SymbolEmit(pos, native.OpCallId, numArgs, spread); err != nil {
		return err
	}
	return nil
}

// handleClosure processes an anonymous function literal and compiles it into a closure with references to free variables.
// It creates a new scope, defines parameters, compiles the body, and emits bytecode to assemble the closure object.
func (c *Functions) handleClosure(node *ast.FuncLit) (int, error) {
	closureName := fmt.Sprintf("__closure_%d", c.closureCounter)
	if err := c.scopes.Enter(tables.UnknownScope, closureName); err != nil { // No struct or func name
		return -1, err
	}
	c.closureCounter++
	// Locals shared by reference (nested closures, &x) live in cells.
	c.scopes.SetCaptured(capturedNames(node.Body, c.ptrMethods))
	params, err := c.functionTable.SymbolsFromFields(node.Type.Params)
	if err != nil {
		return -1, err
	}
	if err = c.scopes.SymbolBoxParams(node.Pos(), params); err != nil {
		return -1, err
	}
	if err = c.copyStructParams(node.Pos(), node.Type.Params, params); err != nil {
		return -1, err
	}
	if err = c.convertParams(node.Pos(), params); err != nil {
		return -1, err
	}
	named, err := c.defineNamedResults(node.Type.Results)
	if err != nil {
		return -1, err
	}
	c.namedResults = append(c.namedResults, named)
	c.results = append(c.results, resultTypes(node.Type.Results))
	err = c.compile(node.Body)
	c.results = c.results[:len(c.results)-1]
	c.namedResults = c.namedResults[:len(c.namedResults)-1]
	if err != nil {
		return -1, err
	}
	if len(named) > 0 {
		if err = c.emitNamedReturn(node.End(), named); err != nil {
			return -1, err
		}
	}
	scope, err := c.scopes.Current()
	if err != nil {
		return -1, err
	}
	if err = checkGotos(scope); err != nil {
		return -1, tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	if scope.LastInstruction() == nil || scope.LastInstruction().Opcode() != native.OpReturnId {
		if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpReturnId, 0); err != nil {
			return -1, err
		}
	}
	//prepare free symbols
	freeSymbols := c.scopes.SymbolFree()
	nParams := c.functionTable.CountParams(node.Type.Params)
	nLocals := c.scopes.SymbolCount()
	code, source, err := c.scopes.Leave()
	if err != nil {
		return -1, err
	}
	compiledFn := c.gk.NewFunc(objects.FrameStatic, closureName, code, nLocals, nParams, isVariadic(node.Type), source)
	if fn, isFunc := compiledFn.(*objects.Func); isFunc {
		fn.SetNamedResults(namedResultSlots(named))
	}
	fn, ok := compiledFn.(*objects.Func)
	if !ok {
		return -1, fmt.Errorf("unexpected function type")
	}
	fn.FreeInitialize(freeSymbols)
	constIndex := c.constants.Add("", compiledFn)
	if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpCreateClosureId, constIndex); err != nil {
		return -1, err
	}
	return constIndex, nil
}

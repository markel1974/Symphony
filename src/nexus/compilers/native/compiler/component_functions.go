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
	c.scopes.SetCaptured(capturedNames(node.Body))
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
	named, err := c.defineNamedResults(node.Type.Results)
	if err != nil {
		return err
	}
	c.namedResults = append(c.namedResults, named)
	err = c.compile(node.Body)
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
	compiledFn := c.gk.NewFunc(objects.FrameStatic, fd.Name, code, nLocals, nParams, false, source)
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
	// append stores its elements by value: copy the appended structs.
	copyFrom := -1
	if id, ok := node.Fun.(*ast.Ident); ok && id.Name == "append" && node.Ellipsis == token.NoPos {
		if _, userDefined := c.scopes.SymbolResolve(id.Name); !userDefined {
			copyFrom = 1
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
			spread := 0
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
		spread := 0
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
		spread := 0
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
			spread := 0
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
		spread := 0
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
				spread := 0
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
			spread := 0
			if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpCallInterfaceId, len(node.Args)+c.multiValueExtra(node), spread, selIdx); err != nil {
				return err
			}
			return nil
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
			spread := 0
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
	spread := 0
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
	spread := 0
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
	for _, result := range node.Results {
		if err := c.compile(result); err != nil {
			return err
		}
		// a struct is returned by value
		if err := emitValueCopy(c.scopes, node.Pos(), result); err != nil {
			return err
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
		spread := 0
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
		spread := 0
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
	fieldList := &ast.FieldList{
		List: make([]*ast.Field, len(node.Call.Args)),
	}
	for i, arg := range node.Call.Args {
		if err := c.compile(arg); err != nil {
			return err
		}
		fieldList.List[i] = &ast.Field{Type: arg}
	}
	closure := &ast.FuncLit{
		Type: &ast.FuncType{Params: fieldList},
		Body: &ast.BlockStmt{List: []ast.Stmt{&ast.ExprStmt{X: node.Call}}},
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
	c.scopes.SetCaptured(capturedNames(node.Body))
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
	named, err := c.defineNamedResults(node.Type.Results)
	if err != nil {
		return -1, err
	}
	c.namedResults = append(c.namedResults, named)
	err = c.compile(node.Body)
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
	compiledFn := c.gk.NewFunc(objects.FrameStatic, closureName, code, nLocals, nParams, false, source)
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

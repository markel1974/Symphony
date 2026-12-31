package compiler

import (
	"fmt"
	"go/ast"
	"go/token"

	"github.com/markel1974/symphony/src/nexus/compilers/native/tables"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/sequencers/native"
)

// ControlFlow is a structure used to manage and compile AST nodes with the associated file sets and scope information.
// It leverages an IGateKeeper for managing object interactions during the compilation process.
type ControlFlow struct {
	gk              objects.IGateKeeper
	fileSet         *token.FileSet
	scopes          *tables.Scopes
	definitionTable *tables.DefinitionTable
	constants       *tables.Constants
	compile         func(node ast.Node) error
}

// NewControlFlow creates and returns a new instance of ControlFlow with the specified gatekeeper and scope parameters.
func NewControlFlow(gk objects.IGateKeeper, constants *tables.Constants, scopes *tables.Scopes, definitionTable *tables.DefinitionTable) *ControlFlow {
	return &ControlFlow{
		gk:              gk,
		constants:       constants,
		scopes:          scopes,
		definitionTable: definitionTable,
	}
}

// Setup initializes the Declarations object with a file set and a compile function, returning an error if any occur.
func (c *ControlFlow) Setup(fileSet *token.FileSet, compile func(node ast.Node) error) error {
	c.fileSet = fileSet
	c.compile = compile
	return nil
}

// Prepare initializes the ControlFlow structure, ensuring it is ready for subsequent compilation tasks and operations.
func (c *ControlFlow) Prepare() error {
	return nil
}

// Compile compiles the AST nodes using the configured compile function and returns an error if the process fails.
func (c *ControlFlow) Compile() error {
	return nil
}

// Finalize finalizes the ControlFlow structure by performing necessary cleanup or concluding operations. Returns an error if it fails.
func (c *ControlFlow) Finalize() error {
	return nil
}

// IfStmt compiles an if statement, handling both 'then' and optional 'else' blocks with associated bytecode instructions.
func (c *ControlFlow) IfStmt(node *ast.IfStmt) error {
	// The if statement is a block: its init (if x := f(); x > 0) is scoped to the
	// condition, the body and the else branches.
	c.scopes.BlockEnter()
	defer c.scopes.BlockLeave()
	if node.Init != nil {
		if err := c.compile(node.Init); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	if err := c.compile(node.Cond); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	// emit conditional jump with temporary address
	jumpNotTruthyPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpFalsyId, 9999)
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	// compile 'then' block
	if err = c.compile(node.Body); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	// if there's an 'else' block, emit jump to skip it
	jumpToEndPos := 0
	if node.Else != nil {
		jumpToEndPos, err = c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	scope, err := c.scopes.Current()
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	// update conditional jump address
	if err = c.scopes.InstructionsChangeOperand(node.Pos(), jumpNotTruthyPos, scope.InstructionsLen()); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	// compile 'else' block if it exists
	if node.Else != nil {
		if err = c.compile(node.Else); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		scope, err = c.scopes.Current()
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		// update jump address to skip else
		if err = c.scopes.InstructionsChangeOperand(node.Pos(), jumpToEndPos, scope.InstructionsLen()); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	return nil
}

// BranchStmt compiles a branch statement, handling 'break' and 'continue' operations within loops or switch statements.
func (c *ControlFlow) BranchStmt(node *ast.BranchStmt) error {
	scope, scopeErr := c.scopes.Current()
	if scopeErr != nil {
		return tables.NewCompilerError(c.fileSet, node, scopeErr.Error())
	}
	label := ""
	if node.Label != nil {
		label = node.Label.Name
	}
	switch node.Tok {
	case token.FALLTHROUGH:
		// The switch compiles its clause bodies consecutively and omits the jump to
		// the end after a clause ending in fallthrough: nothing to emit here.
		return nil
	case token.BREAK, token.CONTINUE, token.GOTO:
	default:
		return tables.NewCompilerError(c.fileSet, node, "unsupported branch statement: %s", node.Tok.String())
	}
	jumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	switch node.Tok {
	case token.BREAK:
		err = scope.AddBreakTo(label, jumpPos)
	case token.CONTINUE:
		err = scope.AddContinueTo(label, jumpPos)
	case token.GOTO:
		if target, known := scope.AddGoto(label, jumpPos); known {
			err = c.scopes.InstructionsChangeOperand(node.Pos(), jumpPos, target)
		}
	}
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	return nil
}

// LabeledStmt compiles L: stmt. The label marks the position goto jumps to and,
// on a loop, switch or select, names it for break L / continue L.
func (c *ControlFlow) LabeledStmt(node *ast.LabeledStmt) error {
	scope, err := c.scopes.Current()
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	pos := scope.InstructionsLen()
	waiting, err := scope.DefineLabel(node.Label.Name, pos)
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	for _, g := range waiting {
		if err = c.scopes.InstructionsChangeOperand(node.Pos(), g, pos); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	switch node.Stmt.(type) {
	case *ast.ForStmt, *ast.RangeStmt, *ast.SwitchStmt, *ast.TypeSwitchStmt, *ast.SelectStmt:
		scope.SetPendingLabel(node.Label.Name)
	}
	return c.compile(node.Stmt)
}

// SwitchStmt processes a given *ast.SwitchStmt node, handles scopes, and generates bytecode for a switch statement.
// It manages compilation of the switch tag, case clauses, default clause, and handles necessary jump instructions.
func (c *ControlFlow) SwitchStmt(node *ast.SwitchStmt) error {
	c.scopes.BlockEnter()
	defer c.scopes.BlockLeave()
	if node.Init != nil {
		if err := c.compile(node.Init); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	scope, err := c.scopes.Current()
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	scope.EnterSwitch()
	defer scope.LeaveSwitch()
	fail := func(e error) error { return tables.NewCompilerError(c.fileSet, node, e.Error()) }

	// The tag is evaluated once, into a temporary. Without a tag each case
	// expression is a condition (switch { case x > 0: ... }).
	var tagSymbol *tables.Symbol
	if node.Tag != nil {
		if err = c.compile(node.Tag); err != nil {
			return fail(err)
		}
		if tagSymbol, err = c.scopes.SymbolDefineUnique("__switch_tag_"); err != nil {
			return fail(err)
		}
		if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), tagSymbol); err != nil {
			return fail(err)
		}
	}

	// Phase 1, dispatch: the case expressions in source order, top to bottom and
	// left to right; the first match jumps to the body of its clause.
	clauses := make([]*ast.CaseClause, len(node.Body.List))
	bodyJumps := make([][]int, len(node.Body.List)) // jumps to patch to each body
	defaultIdx := -1
	for i, stmt := range node.Body.List {
		clause := stmt.(*ast.CaseClause)
		clauses[i] = clause
		if clause.List == nil {
			defaultIdx = i
			continue
		}
		for _, expr := range clause.List {
			if tagSymbol != nil {
				if err = c.scopes.SymbolEmitGet(node.Pos(), tagSymbol); err != nil {
					return fail(err)
				}
			}
			if err = c.compile(expr); err != nil {
				return fail(err)
			}
			if tagSymbol != nil {
				eql, _ := BinaryAdapterFor(token.EQL)
				if _, err = c.scopes.SymbolEmit(node.Pos(), eql.op, eql.arguments...); err != nil {
					return fail(err)
				}
			}
			// no match: skip the jump to the body
			nextPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpFalsyId, 9999)
			if err != nil {
				return fail(err)
			}
			toBody, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
			if err != nil {
				return fail(err)
			}
			bodyJumps[i] = append(bodyJumps[i], toBody)
			if err = c.scopes.InstructionsChangeOperand(node.Pos(), nextPos, scope.InstructionsLen()); err != nil {
				return fail(err)
			}
		}
	}
	// nothing matched: default, if any, else the end
	noMatch, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
	if err != nil {
		return fail(err)
	}
	if defaultIdx >= 0 {
		bodyJumps[defaultIdx] = append(bodyJumps[defaultIdx], noMatch)
	} else if err = scope.AddEndJump(noMatch); err != nil {
		return fail(err)
	}

	// Phase 2, bodies: consecutive in source order, so a clause ending in
	// fallthrough just runs on into the next one (default included).
	for i, clause := range clauses {
		bodyPos := scope.InstructionsLen()
		for _, j := range bodyJumps[i] {
			if err = c.scopes.InstructionsChangeOperand(node.Pos(), j, bodyPos); err != nil {
				return fail(err)
			}
		}
		c.scopes.BlockEnter() // each clause is a block
		for _, stmt := range clause.Body {
			if err = c.compile(stmt); err != nil {
				c.scopes.BlockLeave()
				return fail(err)
			}
		}
		c.scopes.BlockLeave()
		if endsWithFallthrough(clause.Body) {
			if i == len(clauses)-1 {
				return tables.NewCompilerError(c.fileSet, node, "cannot fallthrough final case in switch")
			}
			continue
		}
		if i == len(clauses)-1 {
			break // the last body already ends where the switch does
		}
		endJump, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
		if err != nil {
			return fail(err)
		}
		if err = scope.AddEndJump(endJump); err != nil {
			return fail(err)
		}
	}

	// Back-patch the jumps to the end (clause ends and breaks).
	afterSwitchPos := scope.InstructionsLen()
	for _, pos := range scope.CurrentSwitch().EndJumps {
		if err = c.scopes.InstructionsChangeOperand(node.Pos(), pos, afterSwitchPos); err != nil {
			return fail(err)
		}
	}
	return nil
}

// endsWithFallthrough reports whether a clause body ends with a fallthrough statement.
func endsWithFallthrough(body []ast.Stmt) bool {
	if len(body) == 0 {
		return false
	}
	b, ok := body[len(body)-1].(*ast.BranchStmt)
	return ok && b.Tok == token.FALLTHROUGH
}

// TypeSwitchStmt compiles switch [init;] [v :=] x.(type) { ... }. Like SwitchStmt it
// dispatches first (x evaluated once, the case types tried in source order, nil
// included) and then lays out the clause bodies in the function's own code, so
// break, continue and goto inside them work. In a clause listing a single type v
// has that type, otherwise (several types, nil, default) it holds x itself.
func (c *ControlFlow) TypeSwitchStmt(node *ast.TypeSwitchStmt) error {
	c.scopes.BlockEnter()
	defer c.scopes.BlockLeave()
	if node.Init != nil {
		if err := c.compile(node.Init); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	scope, err := c.scopes.Current()
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	scope.EnterSwitch()
	defer scope.LeaveSwitch()
	fail := func(e error) error { return tables.NewCompilerError(c.fileSet, node, e.Error()) }

	var assertExpr ast.Expr
	bound := "" // the name of v in v := x.(type)
	switch a := node.Assign.(type) {
	case *ast.AssignStmt:
		if len(a.Lhs) != 1 || len(a.Rhs) != 1 {
			return tables.NewCompilerError(c.fileSet, node, "invalid type switch guard")
		}
		if id, ok := a.Lhs[0].(*ast.Ident); ok {
			bound = id.Name
		}
		assertExpr = a.Rhs[0]
	case *ast.ExprStmt:
		assertExpr = a.X
	default:
		return tables.NewCompilerError(c.fileSet, node, "invalid type switch guard")
	}
	typeAssert, ok := assertExpr.(*ast.TypeAssertExpr)
	if !ok {
		return tables.NewCompilerError(c.fileSet, node, "invalid type switch guard")
	}

	// x is evaluated once, into a temporary
	if err = c.compile(typeAssert.X); err != nil {
		return fail(err)
	}
	subject, err := c.scopes.SymbolDefineUnique("__typeswitch_")
	if err != nil {
		return fail(err)
	}
	if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), subject); err != nil {
		return fail(err)
	}
	subjectIdent := &ast.Ident{NamePos: node.Pos(), Name: subject.Name()}
	isNil := func(e ast.Expr) bool {
		id, ok := e.(*ast.Ident)
		return ok && id.Name == "nil"
	}
	// emitAssert pushes x.(T) (and ok when hasOk is 1)
	emitAssert := func(typeExpr ast.Expr, hasOk int) error {
		name, err := tables.GetReceiverType(typeExpr, true)
		if err != nil {
			return err
		}
		if err = c.scopes.SymbolEmitGet(node.Pos(), subject); err != nil {
			return err
		}
		constIndex := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, name))
		_, err = c.scopes.SymbolEmit(node.Pos(), native.OpTypeAssertId, hasOk, constIndex)
		return err
	}

	// Phase 1, dispatch.
	clauses := make([]*ast.CaseClause, len(node.Body.List))
	bodyJumps := make([][]int, len(node.Body.List))
	defaultIdx := -1
	for i, stmt := range node.Body.List {
		clause := stmt.(*ast.CaseClause)
		clauses[i] = clause
		if clause.List == nil {
			defaultIdx = i
			continue
		}
		for _, typeExpr := range clause.List {
			if isNil(typeExpr) {
				// case nil: x == nil
				cond := &ast.BinaryExpr{X: subjectIdent, OpPos: node.Pos(), Op: token.EQL, Y: &ast.Ident{NamePos: node.Pos(), Name: "nil"}}
				if err = c.compile(cond); err != nil {
					return fail(err)
				}
				next, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpFalsyId, 9999)
				if err != nil {
					return fail(err)
				}
				toBody, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
				if err != nil {
					return fail(err)
				}
				bodyJumps[i] = append(bodyJumps[i], toBody)
				if err = c.scopes.InstructionsChangeOperand(node.Pos(), next, scope.InstructionsLen()); err != nil {
					return fail(err)
				}
				continue
			}
			// value, ok := x.(T): the value is dropped on both paths
			if err = emitAssert(typeExpr, 1); err != nil {
				return fail(err)
			}
			next, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpFalsyId, 9999)
			if err != nil {
				return fail(err)
			}
			if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpPopId); err != nil {
				return fail(err)
			}
			toBody, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
			if err != nil {
				return fail(err)
			}
			bodyJumps[i] = append(bodyJumps[i], toBody)
			if err = c.scopes.InstructionsChangeOperand(node.Pos(), next, scope.InstructionsLen()); err != nil {
				return fail(err)
			}
			if _, err = c.scopes.SymbolEmit(node.Pos(), native.OpPopId); err != nil {
				return fail(err)
			}
		}
	}
	noMatch, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
	if err != nil {
		return fail(err)
	}
	if defaultIdx >= 0 {
		bodyJumps[defaultIdx] = append(bodyJumps[defaultIdx], noMatch)
	} else if err = scope.AddEndJump(noMatch); err != nil {
		return fail(err)
	}

	// Phase 2, bodies (fallthrough is not permitted in a type switch).
	for i, clause := range clauses {
		bodyPos := scope.InstructionsLen()
		for _, j := range bodyJumps[i] {
			if err = c.scopes.InstructionsChangeOperand(node.Pos(), j, bodyPos); err != nil {
				return fail(err)
			}
		}
		c.scopes.BlockEnter() // each clause is a block, with its own v
		if bound != "" && bound != "_" {
			typed := len(clause.List) == 1 && !isNil(clause.List[0])
			if typed {
				err = emitAssert(clause.List[0], 0)
			} else {
				err = c.scopes.SymbolEmitGet(node.Pos(), subject)
			}
			if err != nil {
				c.scopes.BlockLeave()
				return fail(err)
			}
			v, err := c.scopes.SymbolDefine(bound)
			if err != nil {
				c.scopes.BlockLeave()
				return fail(err)
			}
			if typed {
				if name, nameErr := tables.GetReceiverType(clause.List[0], true); nameErr == nil {
					c.definitionTable.TypeAssign(v, name)
				}
			}
			if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), v); err != nil {
				c.scopes.BlockLeave()
				return fail(err)
			}
		}
		for _, stmt := range clause.Body {
			if b, isBranch := stmt.(*ast.BranchStmt); isBranch && b.Tok == token.FALLTHROUGH {
				c.scopes.BlockLeave()
				return tables.NewCompilerError(c.fileSet, stmt, "cannot fallthrough in type switch")
			}
			if err = c.compile(stmt); err != nil {
				c.scopes.BlockLeave()
				return fail(err)
			}
		}
		c.scopes.BlockLeave()
		if i == len(clauses)-1 {
			break // the last body already ends where the switch does
		}
		endJump, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
		if err != nil {
			return fail(err)
		}
		if err = scope.AddEndJump(endJump); err != nil {
			return fail(err)
		}
	}

	endPos := scope.InstructionsLen()
	for _, pos := range scope.CurrentSwitch().EndJumps {
		if err = c.scopes.InstructionsChangeOperand(node.Pos(), pos, endPos); err != nil {
			return fail(err)
		}
	}
	return nil
}

// SelectStmt compiles a select statement by emitting a pure-dispatch OpSelect opcode
// followed by the full communication sequence for each case body. The opcode scans
// channel readiness at runtime and jumps to the selected case's body.
//
// Each case body contains the complete send/receive sequence:
//   - receive: push channel, OpChanRecv, bind result to case variable
//   - send: push value, push channel, OpChanSend
//
// Channel readiness is checked via non-consuming peeks on ChanData; the opcode
// performs no channel operations itself. If no case is ready and a default exists,
// the default body is selected. Otherwise the core blocks on all case channels.
func (c *ControlFlow) SelectStmt(node *ast.SelectStmt) error {
	c.scopes.BlockEnter()
	defer c.scopes.BlockLeave()
	scope, err := c.scopes.Current()
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}
	scope.EnterSwitch() // the target of break (plain or labeled) inside a case
	defer scope.LeaveSwitch()

	// Parse all cases to determine structure and resolve channel local indices.
	type selectCase struct {
		isSend      bool
		isDefault   bool
		localIndex  uint32   // local variable slot index holding the channel
		bodyIp      uint32   // instruction position of case body (patched later)
		chName      string   // channel identifier name
		caseVarName string   // variable to bind received value to (recv only)
		valueNode   ast.Expr // value expression for send (nil if none)
		stmt        *ast.CommClause
	}

	var cases []selectCase
	for _, clauseStmt := range node.Body.List {
		clause, ok := clauseStmt.(*ast.CommClause)
		if !ok {
			return tables.NewCompilerError(c.fileSet, clauseStmt, "unexpected node type in select body")
		}

		// Check for default case (no communication statement)
		if clause.Comm == nil {
			cases = append(cases, selectCase{
				isDefault: true,
				stmt:      clause,
			})
			continue
		}

		// Try to parse as send: chan <- value
		if sendStmt, ok := clause.Comm.(*ast.SendStmt); ok {
			ident, ok := sendStmt.Chan.(*ast.Ident)
			if !ok {
				return tables.NewCompilerError(c.fileSet, sendStmt.Chan, "channel must be an identifier")
			}
			chSym, ok := c.scopes.SymbolResolve(ident.Name)
			if !ok {
				return tables.NewCompilerError(c.fileSet, ident, fmt.Sprintf("undefined: %s", ident.Name))
			}
			// Verify channel is in local scope
			if chSym.Scope() != tables.LocalScope {
				return tables.NewCompilerError(c.fileSet, ident, "select channels must be local variables")
			}
			localIndex := uint32(chSym.Index())

			cases = append(cases, selectCase{
				isSend:     true,
				localIndex: localIndex,
				chName:     ident.Name,
				valueNode:  sendStmt.Value,
				stmt:       clause,
			})
			continue
		}

		// Try to parse as receive: x := <-chan or <-chan
		var unaryRhs *ast.UnaryExpr
		var caseVarName string
		if exprStmt, isExpr := clause.Comm.(*ast.ExprStmt); isExpr {
			u, uOk := exprStmt.X.(*ast.UnaryExpr)
			if !uOk || u.Op != token.ARROW {
				return tables.NewCompilerError(c.fileSet, clause.Comm, "invalid select case: expected send or receive")
			}
			unaryRhs = u
		} else if assignStmt, isAssign := clause.Comm.(*ast.AssignStmt); isAssign && len(assignStmt.Lhs) == 1 && len(assignStmt.Rhs) == 1 {
			u, uOk := assignStmt.Rhs[0].(*ast.UnaryExpr)
			if !uOk || u.Op != token.ARROW {
				return tables.NewCompilerError(c.fileSet, clause.Comm, "invalid select case: expected send or receive")
			}
			caseVarIdent, idOk := assignStmt.Lhs[0].(*ast.Ident)
			if !idOk {
				return tables.NewCompilerError(c.fileSet, assignStmt.Lhs[0], "case variable must be an identifier")
			}
			unaryRhs = u
			caseVarName = caseVarIdent.Name
		} else {
			return tables.NewCompilerError(c.fileSet, clause.Comm, "invalid select case: expected send or receive")
		}
		ident, ok := unaryRhs.X.(*ast.Ident)
		if !ok {
			return tables.NewCompilerError(c.fileSet, unaryRhs.X, "channel must be an identifier")
		}
		chSym, ok := c.scopes.SymbolResolve(ident.Name)
		if !ok {
			return tables.NewCompilerError(c.fileSet, ident, fmt.Sprintf("undefined: %s", ident.Name))
		}
		// Verify channel is in local scope
		if chSym.Scope() != tables.LocalScope {
			return tables.NewCompilerError(c.fileSet, ident, "select channels must be local variables")
		}
		localIndex := uint32(chSym.Index())

		cases = append(cases, selectCase{
			isSend:      false,
			localIndex:  localIndex,
			chName:      ident.Name,
			caseVarName: caseVarName,
			stmt:        clause,
		})
	}

	if len(cases) == 0 {
		return tables.NewCompilerError(c.fileSet, node, "select with no cases")
	}

	// Emit OpSelect with placeholder table index (will be back-patched).
	selectPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpSelectId, 9999)
	if err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}

	// Track trailing jump positions for back-patching to end-of-select.
	var endJumpPositions []int

	// Compile each case body, emitting the full communication sequence.
	for i := range cases {
		bodyIp := uint32(scope.InstructionsLen())
		cases[i].bodyIp = bodyIp

		clause := cases[i].stmt

		if cases[i].isDefault {
			// Default case: just compile the body statements (no communication)
			c.scopes.BlockEnter() // each clause is a block
			for _, stmt := range clause.Body {
				if err := c.compile(stmt); err != nil {
					c.scopes.BlockLeave()
					return tables.NewCompilerError(c.fileSet, clause, err.Error())
				}
			}
			c.scopes.BlockLeave()
		} else if cases[i].isSend {
			// Send case: push channel, push value, OpChanSend.
			// OpChanSend pops the value first (top of stack), then the channel,
			// so the channel must be pushed before the value.
			chSym, ok := c.scopes.SymbolResolve(cases[i].chName)
			if !ok {
				return tables.NewCompilerError(c.fileSet, clause, fmt.Sprintf("undefined: %s", cases[i].chName))
			}
			if err := c.scopes.SymbolEmitGet(clause.Comm.Pos(), chSym); err != nil {
				return tables.NewCompilerError(c.fileSet, clause, err.Error())
			}
			// Push the value to send
			if err := c.compile(cases[i].valueNode); err != nil {
				return tables.NewCompilerError(c.fileSet, clause, err.Error())
			}
			// Emit OpChanSend (pops value then channel)
			if _, err := c.scopes.SymbolEmit(clause.Comm.Pos(), native.OpChanSendId); err != nil {
				return tables.NewCompilerError(c.fileSet, clause, err.Error())
			}
			// Compile any additional body statements
			c.scopes.BlockEnter() // each clause is a block
			for _, stmt := range clause.Body {
				if err := c.compile(stmt); err != nil {
					c.scopes.BlockLeave()
					return tables.NewCompilerError(c.fileSet, clause, err.Error())
				}
			}
			c.scopes.BlockLeave()
		} else {
			// Receive case: push channel, OpChanRecv, bind to case variable
			// Push the channel
			chSym, ok := c.scopes.SymbolResolve(cases[i].chName)
			if !ok {
				return tables.NewCompilerError(c.fileSet, clause, fmt.Sprintf("undefined: %s", cases[i].chName))
			}
			if err := c.scopes.SymbolEmitGet(clause.Comm.Pos(), chSym); err != nil {
				return tables.NewCompilerError(c.fileSet, clause, err.Error())
			}
			// Emit OpChanRecv (pops channel, pushes received value)
			if _, err := c.scopes.SymbolEmit(clause.Comm.Pos(), native.OpChanRecvId); err != nil {
				return tables.NewCompilerError(c.fileSet, clause, err.Error())
			}
			// Bind the received value to the case variable, or discard it for bare <-ch / _ = <-ch
			if cases[i].caseVarName == "" || cases[i].caseVarName == "_" {
				if _, err := c.scopes.SymbolEmit(clause.Comm.Pos(), native.OpPopId); err != nil {
					return tables.NewCompilerError(c.fileSet, clause, err.Error())
				}
			} else {
				caseVarSym, caseVarErr := c.scopes.SymbolResolveOrDefine(cases[i].caseVarName)
				if caseVarErr != nil {
					return tables.NewCompilerError(c.fileSet, clause, caseVarErr.Error())
				}
				if err := c.scopes.SymbolEmitSetAndPop(clause.Comm.Pos(), caseVarSym); err != nil {
					return tables.NewCompilerError(c.fileSet, clause, err.Error())
				}
			}
			// Compile any additional body statements
			c.scopes.BlockEnter() // each clause is a block
			for _, stmt := range clause.Body {
				if err := c.compile(stmt); err != nil {
					c.scopes.BlockLeave()
					return tables.NewCompilerError(c.fileSet, clause, err.Error())
				}
			}
			c.scopes.BlockLeave()
		}

		// Emit unconditional jump to end of select (placeholder, back-patched later).
		// Go has no fall-through in select cases.
		jumpPos, err := c.scopes.SymbolEmit(clause.Pos(), native.OpJumpId, 9999)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, clause, err.Error())
		}
		endJumpPositions = append(endJumpPositions, jumpPos)
	}

	// Build the select table bytes with correct bodyIp values.
	// The layout is defined by the contracts.Select* constants shared
	// with the OpSelect executor.
	tableData := make([]byte, objects.SelectTableLen(len(cases)))

	// Write case count (little-endian uint32) into the header.
	tableData[0] = byte(len(cases) & 0xFF)
	tableData[1] = byte((len(cases) >> 8) & 0xFF)
	tableData[2] = byte((len(cases) >> 16) & 0xFF)
	tableData[3] = byte((len(cases) >> 24) & 0xFF)

	// Write each case entry.
	for i, cse := range cases {
		offset := objects.SelectTableHeaderLen + i*objects.SelectTableCaseLen
		if cse.isSend {
			tableData[offset+objects.SelectCaseIsSendOffset] = 1
		}
		if cse.isDefault {
			tableData[offset+objects.SelectCaseIsDefaultOffset] = 1
		}
		// localIndex (3 bytes LE)
		tableData[offset+objects.SelectCaseLocalIdxOffset] = byte(cse.localIndex & 0xFF)
		tableData[offset+objects.SelectCaseLocalIdxOffset+1] = byte((cse.localIndex >> 8) & 0xFF)
		tableData[offset+objects.SelectCaseLocalIdxOffset+2] = byte((cse.localIndex >> 16) & 0xFF)
		// bodyIp (4 bytes LE)
		tableData[offset+objects.SelectCaseBodyIpOffset] = byte(cse.bodyIp & 0xFF)
		tableData[offset+objects.SelectCaseBodyIpOffset+1] = byte((cse.bodyIp >> 8) & 0xFF)
		tableData[offset+objects.SelectCaseBodyIpOffset+2] = byte((cse.bodyIp >> 16) & 0xFF)
		tableData[offset+objects.SelectCaseBodyIpOffset+3] = byte((cse.bodyIp >> 24) & 0xFF)
	}

	// Create SelectTable object and add to constants.
	selectTable := c.gk.NewSelectTable(objects.FrameStatic, tableData)
	tableIdx := c.constants.Add("", selectTable)

	// Back-patch OpSelect with the real table index.
	if err = c.scopes.InstructionsChangeOperand(node.Pos(), selectPos, tableIdx); err != nil {
		return tables.NewCompilerError(c.fileSet, node, err.Error())
	}

	// Back-patch all trailing jumps to point to the instruction after the select.
	endIp := scope.InstructionsLen()
	endJumpPositions = append(endJumpPositions, scope.CurrentSwitch().EndJumps...)
	for _, jumpPos := range endJumpPositions {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), jumpPos, endIp); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}

	return nil
}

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
	if node.Tok == token.BREAK {
		if scope.CurrentSwitch() != nil {
			breakJumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
			if err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			if err = scope.AddEndJump(breakJumpPos); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		} else if scope.CurrentLoop() != nil { // Otherwise, check if we're in a loop
			breakJumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
			if err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			if err = scope.AddBreak(breakJumpPos); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		} else {
			return tables.NewCompilerError(c.fileSet, node, "break statement not within a loop or switch")
		}
		return nil
	}

	if node.Tok == token.CONTINUE {
		// SymbolEmit an unconditional jump with a temporary address
		continueJumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		// add the position of this 'continue' to the loop context
		if err = scope.AddContinue(continueJumpPos); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		return nil
	}

	return tables.NewCompilerError(c.fileSet, node, "unsupported branch statement: %s", node.Tok.String())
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
	scope, scopeErr := c.scopes.Current()
	if scopeErr != nil {
		return tables.NewCompilerError(c.fileSet, node, scopeErr.Error())
	}
	scope.EnterSwitch()

	// 1. Compile the expression (tag) and store it in a temporary variable to avoid recalculation.
	var tagSymbol *tables.Symbol
	if node.Tag != nil {
		err := c.compile(node.Tag)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		tagSymbol, err = c.scopes.SymbolDefineUnique("__switch_tag_")
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		if err = c.scopes.SymbolEmitDefineAndPop(node.Pos(), tagSymbol); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}

	var defaultClause *ast.CaseClause
	var jumpsToNextCase []int
	// 2. Iterate over all 'case' statements (except 'default', which we handle at the end)
	for _, clauseStmt := range node.Body.List {
		clause := clauseStmt.(*ast.CaseClause)
		// Save the default clause for later. A 'default' clause has no case
		// expressions (clause.List == nil), so this check must happen *before*
		// the range loop below, which would otherwise iterate zero times and
		// never detect the default clause.
		if clause.List == nil {
			defaultClause = clause
			continue
		}
		for _, clauseEntry := range clause.List {
			// Back-patch: connect previous case jumps to this one
			afterPreviousCasePos := scope.InstructionsLen()
			for _, pos := range jumpsToNextCase {
				if err := c.scopes.InstructionsChangeOperand(node.Pos(), pos, afterPreviousCasePos); err != nil {
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
			}
			jumpsToNextCase = []int{}
			// 3. Compile case condition (e.g. tag == val1)
			if tagSymbol != nil {
				if err := c.scopes.SymbolEmitGet(node.Pos(), tagSymbol); err != nil {
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
			}
			if err := c.compile(clauseEntry); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			eql, ok := BinaryAdapterFor(token.EQL)
			if !ok {
				return tables.NewCompilerError(c.fileSet, node, "unhandled binary op: %s", token.EQL)
			}
			if _, err := c.scopes.SymbolEmit(node.Pos(), eql.op, eql.arguments...); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			// 4. Jump to the next-case if the condition is false
			jumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpFalsyId, 9999)
			if err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			jumpsToNextCase = append(jumpsToNextCase, jumpPos)
			// 5. Compile case body
			c.scopes.BlockEnter() // each clause is a block
			for _, stmt := range clause.Body {
				if err = c.compile(stmt); err != nil {
					c.scopes.BlockLeave()
					return tables.NewCompilerError(c.fileSet, node, err.Error())
				}
			}
			c.scopes.BlockLeave()
			// 6. add jump to end of switch (Go has no fall-through)
			endJumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
			if err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			if err = scope.AddEndJump(endJumpPos); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		}
	}
	// 7. Compile 'default' if it exists
	afterLastCasePos := scope.InstructionsLen()
	for _, pos := range jumpsToNextCase {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), pos, afterLastCasePos); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	if defaultClause != nil {
		c.scopes.BlockEnter() // each clause is a block
		for _, stmt := range defaultClause.Body {
			if err := c.compile(stmt); err != nil {
				c.scopes.BlockLeave()
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		}
		c.scopes.BlockLeave()
	}
	// 8. Final back-patch: update all jumps to end
	afterSwitchPos := scope.InstructionsLen()
	for _, pos := range scope.CurrentSwitch().EndJumps {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), pos, afterSwitchPos); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	scope.LeaveSwitch()
	return nil
}

// TypeSwitchStmt processes a type switch statement, handling case clauses, default clause, and generating necessary bytecode.
func (c *ControlFlow) TypeSwitchStmt(node *ast.TypeSwitchStmt) error {
	scope, scopeErr := c.scopes.Current()
	if scopeErr != nil {
		return tables.NewCompilerError(c.fileSet, node, scopeErr.Error())
	}
	scope.EnterSwitch()

	assignStmt, assignStmtOk := node.Assign.(*ast.AssignStmt)
	if !assignStmtOk {
		return tables.NewCompilerError(c.fileSet, node, "unexpected assign statement for type switch %v", node.Assign)
	}
	if len(assignStmt.Rhs) == 0 {
		return tables.NewCompilerError(c.fileSet, node, "empty right hand side for type switch")
	}
	typeAssertExpr, typeAssertExprOk := assignStmt.Rhs[0].(*ast.TypeAssertExpr)
	if !typeAssertExprOk {
		return tables.NewCompilerError(c.fileSet, node, "unexpected assign statement for type switch %v", assignStmt.Rhs[0])
	}
	interfaceExpr := typeAssertExpr.X

	var jumpsToEnd []int
	var jumpToNextCasePos = -1

	// iterate over all 'case' clauses (excluding 'default')
	for _, clauseStmt := range node.Body.List {
		clause, ok := clauseStmt.(*ast.CaseClause)
		if !ok || clause.List == nil {
			continue
		}

		if jumpToNextCasePos != -1 {
			if err := c.scopes.InstructionsChangeOperand(node.Pos(), jumpToNextCasePos, scope.InstructionsLen()); err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		}

		if err := c.compile(interfaceExpr); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		targetTypeName := clause.List[0].(*ast.Ident).Name
		hasOk := 1 //default emit hasOk
		constIndex := c.constants.AddOrGet("", c.gk.NewString(objects.FrameStatic, targetTypeName))
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpTypeAssertId, hasOk, constIndex); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		var err error
		jumpToNextCasePos, err = c.scopes.SymbolEmit(node.Pos(), native.OpJumpFalsyId, 9999)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}

		// success path
		if err = c.scopes.Enter(tables.LocalScope, ""); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		variableName := assignStmt.Lhs[0].(*ast.Ident).Name
		caseVarSymbol, err := c.scopes.SymbolDefine(variableName)
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		c.definitionTable.TypeAssign(caseVarSymbol, targetTypeName)

		if err = c.scopes.SymbolEmitSetAndPop(node.Pos(), caseVarSymbol); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		c.scopes.BlockEnter() // each clause is a block
		for _, stmt := range clause.Body {
			if err = c.compile(stmt); err != nil {
				c.scopes.BlockLeave()
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		}
		c.scopes.BlockLeave()
		// 1. Before leaving the scope, save the last instruction generated within it.
		innerScope, err := c.scopes.Current()
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
		lastInstructionInCase := innerScope.LastInstruction()

		// 2. Now leave the scope and get the generated bytecode.
		caseBytecode, source, err := c.scopes.Leave()
		if err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}

		// 3. add case bytecode to outer scope.
		if _, err = c.scopes.InstructionsAppend(caseBytecode, source); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}

		// 4. Now, in the outer scope, check the instruction we saved.
		// If it's not a 'return', add the jump to end.
		if lastInstructionInCase == nil || lastInstructionInCase.Opcode() != native.OpReturnId {
			jumpPos, err := c.scopes.SymbolEmit(node.Pos(), native.OpJumpId, 9999)
			if err != nil {
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
			jumpsToEnd = append(jumpsToEnd, jumpPos)
		}
	}

	// Final landing for last failed case
	if jumpToNextCasePos != -1 {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), jumpToNextCasePos, scope.InstructionsLen()); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}

	// Clean the stack from last remaining 'result' (undefined)
	if len(node.Body.List) > 0 {
		if _, err := c.scopes.SymbolEmit(node.Pos(), native.OpPopId); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}

	// Compile 'default' if exists
	if defaultClause := c.findDefault(node.Body); defaultClause != nil {
		c.scopes.BlockEnter() // each clause is a block
		for _, stmt := range defaultClause.Body {
			if err := c.compile(stmt); err != nil {
				c.scopes.BlockLeave()
				return tables.NewCompilerError(c.fileSet, node, err.Error())
			}
		}
		c.scopes.BlockLeave()
	}

	// Final back-patching of all jumps to end
	endPos := scope.InstructionsLen()
	for _, pos := range jumpsToEnd {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), pos, endPos); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}
	for _, pos := range scope.CurrentSwitch().EndJumps {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), pos, endPos); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}

	scope.LeaveSwitch()
	return nil
}

// findDefault traverses a block statement to find the first default case clause and returns it, or nil if none exists.
func (c *ControlFlow) findDefault(list *ast.BlockStmt) *ast.CaseClause {
	for _, clauseStmt := range list.List {
		if clause, ok := clauseStmt.(*ast.CaseClause); ok {
			if clause.List == nil {
				return clause
			}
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
	for _, jumpPos := range endJumpPositions {
		if err := c.scopes.InstructionsChangeOperand(node.Pos(), jumpPos, endIp); err != nil {
			return tables.NewCompilerError(c.fileSet, node, err.Error())
		}
	}

	return nil
}

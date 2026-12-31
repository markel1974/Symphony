package tables

import (
	"fmt"
	"go/token"

	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

// SwitchScope represents the scope of a switch statement during compilation, storing positions for end jump instructions.
type SwitchScope struct {
	EndJumps []int
}

// LoopScope represents the scope of a loop during compilation, tracking break and continue positions within the loop.
type LoopScope struct {
	BreakPositions         []int
	ContinuePositions      []int
	ContinueTargetPosition int
}

// CompilationScope represents the current state of compilation including instructions, emitted instructions,
// loop and switch constructs. It facilitates tracking compilation progress and managing break/continue semantics.
type CompilationScope struct {
	instructions        []byte
	instructionsHelper  *opcodes.Instructions
	lastInstruction     *EmittedInstruction
	previousInstruction *EmittedInstruction
	loopScopes          []*LoopScope
	switchScopes        []*SwitchScope
	source              map[int]int
	// breakTargets holds the enclosing loops, switches and selects, innermost
	// last: the targets of break and continue, plain or labeled.
	breakTargets []*breakTarget
	// pendingLabel is the label of the statement being compiled (L: for ...),
	// taken by the loop/switch/select it labels.
	pendingLabel string
	// labels maps every label defined so far to its instruction position, and
	// gotos the forward gotos waiting for their label (see AddGoto).
	labels map[string]int
	gotos  map[string][]int
}

// breakTarget is a statement break can leave: a loop (continue too) or a switch/select.
type breakTarget struct {
	label string
	loop  *LoopScope
	sw    *SwitchScope
}

// NewCompilationScope initializes and returns a new instance of CompilationScope with default values.
func NewCompilationScope() *CompilationScope {
	return &CompilationScope{
		instructionsHelper:  opcodes.NewInstructions([]byte{}),
		instructions:        []byte{},
		lastInstruction:     nil,
		previousInstruction: nil,
		loopScopes:          []*LoopScope{},
		switchScopes:        []*SwitchScope{},
		source:              make(map[int]int),
	}
}

// SetSource associates a source position with the given instruction position in the compilation scope.
func (c *CompilationScope) SetSource(opPos int, p token.Pos) {
	c.source[opPos] = int(p)
}

// Source returns the mapping of instruction positions to source positions in the current compilation scope.
func (c *CompilationScope) Source() map[int]int {
	return c.source
}

// Instructions returns the bytecode instructions currently stored in the compilation scope.
func (c *CompilationScope) Instructions() []byte {
	return c.instructions
}

// InstructionsLen returns the length of the instructions slice in the current CompilationScope.
func (c *CompilationScope) InstructionsLen() int {
	return len(c.instructions)
}

// LastInstruction returns the last emitted instruction in the current compilation scope.
func (c *CompilationScope) LastInstruction() *EmittedInstruction {
	return c.lastInstruction
}

// PreviousInstruction returns the previously emitted instruction in the current compilation scope.
func (c *CompilationScope) PreviousInstruction() *EmittedInstruction {
	return c.previousInstruction
}

// SetLastInstruction sets the last emitted instruction for this compilation scope.
func (c *CompilationScope) SetLastInstruction(instruction *EmittedInstruction) {
	c.lastInstruction = instruction
}

// SetPreviousInstruction sets the previous emitted instruction for the current compilation scope.
func (c *CompilationScope) SetPreviousInstruction(instruction *EmittedInstruction) {
	c.previousInstruction = instruction
}

// InstructionsGet retrieves the instruction at the specified position in the instructions slice of the compilation scope.
// Returns the instruction as a byte or an error if the position is invalid (e.g., out of bounds).
func (c *CompilationScope) InstructionsGet(opPos int) (opcodes.OpcodeId, error) {
	c.instructionsHelper.Assign(c.instructions)
	opcodeId, _, ok := c.instructionsHelper.Header(uint(opPos))
	if !ok {
		return 0, fmt.Errorf("invalid instruction position: %d", opPos)
	}
	return opcodeId, nil
}

// InstructionsAppend appends a byte slice to the instructions of the current compilation scope and returns any errors encountered.
func (c *CompilationScope) InstructionsAppend(instruction []byte) (int, error) {
	posNewInstruction := c.InstructionsLen()
	c.instructions = append(c.instructions, instruction...)
	return posNewInstruction, nil
}

// InstructionsReplace replaces a slice of instructions starting at the specified position with the provided new instructions.
func (c *CompilationScope) InstructionsReplace(opPos int, newInstruction []byte) error {
	for i := 0; i < len(newInstruction); i++ {
		newOpPos := opPos + i
		if newOpPos < 0 || newOpPos >= len(c.instructions) {
			return fmt.Errorf("invalid instruction position: %d", newOpPos)
		}
		c.instructions[newOpPos] = newInstruction[i]
	}
	return nil
}

// EnterLoop appends a new loop context onto the stack, initializing break positions for the loop.
func (c *CompilationScope) EnterLoop() {
	loop := &LoopScope{BreakPositions: []int{}}
	c.loopScopes = append(c.loopScopes, loop)
	c.breakTargets = append(c.breakTargets, &breakTarget{label: c.takeLabel(), loop: loop})
}

// LeaveLoop removes the innermost loop context from the stack of loop scopes.
func (c *CompilationScope) LeaveLoop() {
	c.loopScopes = c.loopScopes[:len(c.loopScopes)-1]
	c.breakTargets = c.breakTargets[:len(c.breakTargets)-1]
}

// SetPendingLabel records the label of the statement about to be compiled.
func (c *CompilationScope) SetPendingLabel(label string) {
	c.pendingLabel = label
}

// takeLabel returns and clears the pending label.
func (c *CompilationScope) takeLabel() string {
	l := c.pendingLabel
	c.pendingLabel = ""
	return l
}

// findTarget returns the target of break/continue: the innermost one
// (the innermost loop when loopOnly) or the one with the given label.
func (c *CompilationScope) findTarget(label string, loopOnly bool) *breakTarget {
	for i := len(c.breakTargets) - 1; i >= 0; i-- {
		t := c.breakTargets[i]
		if label != "" {
			if t.label == label {
				return t
			}
			continue
		}
		if !loopOnly || t.loop != nil {
			return t
		}
	}
	return nil
}

// AddBreakTo records a break (labeled if label != "") jumping out of its target.
func (c *CompilationScope) AddBreakTo(label string, pos int) error {
	t := c.findTarget(label, false)
	if t == nil {
		if label != "" {
			return fmt.Errorf("invalid break label %s", label)
		}
		return fmt.Errorf("break statement not within a loop, switch or select")
	}
	if t.loop != nil {
		t.loop.BreakPositions = append(t.loop.BreakPositions, pos)
	} else {
		t.sw.EndJumps = append(t.sw.EndJumps, pos)
	}
	return nil
}

// AddContinueTo records a continue (labeled if label != "") of its loop.
func (c *CompilationScope) AddContinueTo(label string, pos int) error {
	t := c.findTarget(label, true)
	if t == nil || t.loop == nil {
		if label != "" {
			return fmt.Errorf("invalid continue label %s", label)
		}
		return fmt.Errorf("continue statement not within a loop")
	}
	t.loop.ContinuePositions = append(t.loop.ContinuePositions, pos)
	return nil
}

// DefineLabel records the position of a label, returning the forward gotos
// waiting for it (to be patched to pos).
func (c *CompilationScope) DefineLabel(label string, pos int) ([]int, error) {
	if c.labels == nil {
		c.labels = map[string]int{}
	}
	if _, dup := c.labels[label]; dup {
		return nil, fmt.Errorf("label %s already defined", label)
	}
	c.labels[label] = pos
	waiting := c.gotos[label]
	delete(c.gotos, label)
	return waiting, nil
}

// AddGoto records a goto emitted at pos: it returns the label position when
// already defined (backward goto), otherwise keeps it until DefineLabel.
func (c *CompilationScope) AddGoto(label string, pos int) (int, bool) {
	if target, ok := c.labels[label]; ok {
		return target, true
	}
	if c.gotos == nil {
		c.gotos = map[string][]int{}
	}
	c.gotos[label] = append(c.gotos[label], pos)
	return 0, false
}

// UnresolvedGotos returns the labels used by a goto but never defined.
func (c *CompilationScope) UnresolvedGotos() []string {
	var out []string
	for l := range c.gotos {
		out = append(out, l)
	}
	return out
}

// CurrentLoop retrieves the most recently entered loop scope or returns nil if no loop scope exists.
func (c *CompilationScope) CurrentLoop() *LoopScope {
	if len(c.loopScopes) == 0 {
		return nil
	}
	return c.loopScopes[len(c.loopScopes)-1]
}

// AddBreak adds the position of a break statement to the current loop's break positions. Returns an error if no loop exists.
func (c *CompilationScope) AddBreak(pos int) error {
	loop := c.CurrentLoop()
	if loop == nil {
		return fmt.Errorf("break statement not within a loop")
	}
	loop.BreakPositions = append(loop.BreakPositions, pos)
	return nil
}

// AddContinue adds the given position to the current loop's continue positions if inside a valid loop, otherwise returns an error.
func (c *CompilationScope) AddContinue(pos int) error {
	loop := c.CurrentLoop()
	if loop == nil {
		return fmt.Errorf("continue statement not within a loop")
	}
	loop.ContinuePositions = append(loop.ContinuePositions, pos)
	return nil
}

// EnterSwitch adds a new switch context to the stack of switch scopes.
func (c *CompilationScope) EnterSwitch() {
	sw := &SwitchScope{EndJumps: []int{}}
	c.switchScopes = append(c.switchScopes, sw)
	c.breakTargets = append(c.breakTargets, &breakTarget{label: c.takeLabel(), sw: sw})
}

// LeaveSwitch removes the most recent switch scope from the stack of switch scopes.
func (c *CompilationScope) LeaveSwitch() {
	c.switchScopes = c.switchScopes[:len(c.switchScopes)-1]
	c.breakTargets = c.breakTargets[:len(c.breakTargets)-1]
}

// CurrentSwitch returns the most recently entered SwitchScope, or nil if no switch scopes exist in the CompilationScope.
func (c *CompilationScope) CurrentSwitch() *SwitchScope {
	if len(c.switchScopes) == 0 {
		return nil
	}
	return c.switchScopes[len(c.switchScopes)-1]
}

// AddEndJump adds the position of an end jump to the current switch scope. Returns an error if not within a switch context.
func (c *CompilationScope) AddEndJump(pos int) error {
	s := c.CurrentSwitch()
	if s == nil {
		return fmt.Errorf("break or case statement not within a switch")
	}
	s.EndJumps = append(s.EndJumps, pos)
	return nil
}

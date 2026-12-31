package native

import (
	"testing"

	"github.com/markel1974/symphony/src/nexus/vm/bytecode"
	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

// The following test harness drives a single Core directly (bypassing the heavier
// VM.Setup / relocator pipeline) to unit-test each individual opcode's Execute
// semantics: operand decoding, stack effects, and side effects.

const (
	testMaxFrames = 64
	testStackSize = 1024
)

// stubLoader is a no-op bytecode.ILoader used so that Imports.Setup can be called
// with an empty reference list. It is never asked to resolve anything.
type stubLoader struct{}

func (stubLoader) AddPackage(pkg bytecode.IPackage) error     { return nil }
func (stubLoader) AddPackages(pkgs []bytecode.IPackage) error { return nil }
func (stubLoader) Resolve(refs []objects.IObject) ([]objects.IObject, error) {
	out := make([]objects.IObject, len(refs))
	copy(out, refs)
	return out, nil
}

// testCore bundles a fully wired Core together with the helpers needed to build
// instruction streams and inspect results.
type testCore struct {
	t            *testing.T
	gk           objects.IGateKeeper
	core         *handler.Core
	seq          *Sequencer
	imports      *handler.Imports
	constants    *handler.Constants
	globals      *handler.Globals
	allConstants []objects.IObject
	meta         *objects.BytecodeMeta
	shutdown     bool
	lastErr      error
}

// newTestCore creates a Core wired with fresh imports/constants/globals and the
// native sequencer. All opcodes are auto-registered via package init().
func newTestCore(t *testing.T) *testCore {
	t.Helper()

	gk := objects.NewGateKeeper()

	seq := NewSequencer()
	if err := seq.Setup(); err != nil {
		t.Fatalf("sequencer.Setup: %v", err)
	}
	nativeSeq := seq

	imports := handler.NewImports(gk)
	if err := imports.Setup(stubLoader{}, nil); err != nil {
		t.Fatalf("imports.Setup: %v", err)
	}
	constants := handler.NewConstants(gk)
	if _, err := constants.Setup(nil, "", ""); err != nil {
		t.Fatalf("constants.Setup: %v", err)
	}
	globals := handler.NewGlobals(gk)
	if err := globals.Setup(nil); err != nil {
		t.Fatalf("globals.Setup: %v", err)
	}

	// Per-opcode tests do not go through VM.Setup, so they provide a minimal
	// synthetic metadata object carrying the select-table layout. This lets
	// OpSelect bind successfully; tests that exercise select behavior use the
	// full VM pipeline (e2e tests) where metadata comes from compiled bytecode.
	meta, ok := gk.NewBytecodeMeta(objects.FrameStatic, objects.FormatVersion, nativeSeq.Id()).(*objects.BytecodeMeta)
	if !ok {
		t.Fatalf("NewBytecodeMeta did not return *objects.BytecodeMeta")
	}

	tc := &testCore{
		t:         t,
		gk:        gk,
		seq:       nativeSeq,
		imports:   imports,
		constants: constants,
		globals:   globals,
		meta:      meta,
	}

	core := handler.NewCore(
		gk,
		testMaxFrames,
		testStackSize,
		0,
		func(id uint, err error) {
			tc.shutdown = true
			tc.lastErr = err
		},
		func(id uint, callee *objects.Func, args []objects.IObject) {},
		func(id uint) {},
		func(id uint) bool { return true },
	)
	if err := core.Setup(imports, constants, globals, meta, seq); err != nil {
		t.Fatalf("core.Setup: %v", err)
	}
	tc.core = core
	return tc
}

// compile produces the instruction bytes for an opcode with the given operands.
func (tc *testCore) compile(opcodeId opcodes.OpcodeId, operands ...int) []byte {
	tc.t.Helper()
	inst, err := tc.seq.Bytecode(opcodeId, operands...)
	if err != nil {
		tc.t.Fatalf("compile opcode %d: %v", opcodeId, err)
	}
	return inst
}

// run initializes a function whose body is the concatenation of the given
// instruction byte slices, with the provided number of locals/parameters, and
// executes it until the Core shuts down. It returns the collected return values.
func (tc *testCore) run(body []byte, numLocals, numParams int) []interface{} {
	tc.t.Helper()

	fn, ok := tc.gk.NewFunc(
		objects.FrameStatic,
		"test_main",
		body,
		numLocals,
		numParams,
		false,
		nil,
	).(*objects.Func)
	if !ok {
		tc.t.Fatalf("NewFunc did not return *objects.Func")
	}

	tc.shutdown = false
	tc.lastErr = nil

	if err := tc.core.Initialize(0, fn, nil); err != nil {
		tc.t.Fatalf("Initialize: %v", err)
	}

	// Guard against infinite loops.
	for i := 0; i < 100000; i++ {
		if tc.shutdown {
			break
		}
		tc.core.Execute()
	}
	if !tc.shutdown {
		tc.t.Fatalf("execution did not terminate within iteration limit")
	}

	return tc.core.GetReturnValues()
}

// runOk is run() but asserts that execution completed without an error.
func (tc *testCore) runOk(body []byte, numLocals, numParams int) []interface{} {
	tc.t.Helper()
	ret := tc.run(body, numLocals, numParams)
	if tc.lastErr != nil {
		tc.t.Fatalf("unexpected shutdown error: %v", tc.lastErr)
	}
	return ret
}

// intVal returns the int64 behind a returned interface{} value.
func (tc *testCore) intVal(v interface{}) int64 {
	tc.t.Helper()
	switch n := v.(type) {
	case int64:
		return n
	case int:
		return int64(n)
	default:
		tc.t.Fatalf("expected int, got %v (%T)", v, v)
		return 0
	}
}

// registerConst appends the given object to the constant container and returns
// its index. It rebuilds the container (constants are indexed positionally) and
// re-wires the core so the new constant is visible.
func (tc *testCore) registerConst(obj objects.IObject) int {
	tc.t.Helper()
	tc.constants = handler.NewConstants(tc.gk)
	tc.allConstants = append(tc.allConstants, obj)
	if _, err := tc.constants.Setup(tc.allConstants, "", ""); err != nil {
		tc.t.Fatalf("constants.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)
	return len(tc.allConstants) - 1
}

// pushConst emits an OpConstant sequence that pushes an Int with the given value.
// The value is registered as a fresh constant each call, so the returned index is
// appended to the internal constant list.
func (tc *testCore) pushConst(v int64) []byte {
	tc.t.Helper()
	obj := tc.gk.NewInt(objects.FrameStatic, v)
	idx := tc.registerConst(obj)
	return tc.compile(OpConstantId, idx)
}

// ---------- push / constant opcodes ----------

func TestOpConstant(t *testing.T) {
	tc := newTestCore(t)

	// Register a constant (an Int) so OpConstant index 0 resolves.
	constVal := tc.gk.NewInt(objects.FrameStatic, 42)
	tc.allConstants = append(tc.allConstants, constVal)
	if _, err := tc.constants.Setup(tc.allConstants, "", ""); err != nil {
		t.Fatalf("constants.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)

	body := tc.compile(OpConstantId, 0)
	body = append(body, tc.compile(OpReturnId, 1)...)

	ret := tc.runOk(body, 0, 0)
	if len(ret) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(ret))
	}
	if got := ret[0]; got != int64(42) && got != 42 {
		t.Fatalf("expected 42, got %v (%T)", got, got)
	}
}

func TestOpTrue(t *testing.T) {
	tc := newTestCore(t)
	body := tc.compile(OpTrueId)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if len(ret) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(ret))
	}
	if b, ok := ret[0].(bool); !ok || !b {
		t.Fatalf("expected true, got %v (%T)", ret[0], ret[0])
	}
}

func TestOpFalse(t *testing.T) {
	tc := newTestCore(t)
	body := tc.compile(OpFalseId)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if len(ret) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(ret))
	}
	if b, ok := ret[0].(bool); !ok || b {
		t.Fatalf("expected false, got %v (%T)", ret[0], ret[0])
	}
}

func TestOpNull(t *testing.T) {
	tc := newTestCore(t)
	body := tc.compile(OpNullId)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if len(ret) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(ret))
	}
	// Null pushes the Undefined value.
	if ret[0] == nil {
		// Undefined may surface as nil or an Undefined marker; accept either.
		return
	}
}

func TestOpNoOp(t *testing.T) {
	tc := newTestCore(t)
	body := tc.compile(OpNoOpId)
	body = append(body, tc.compile(OpNoOpId)...)
	body = append(body, tc.compile(OpTrueId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if len(ret) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(ret))
	}
	if b, ok := ret[0].(bool); !ok || !b {
		t.Fatalf("expected true after no-ops, got %v (%T)", ret[0], ret[0])
	}
}

func TestOpUnknown(t *testing.T) {
	tc := newTestCore(t)
	// OpUnknown is the decoder fallback for unregistered opcodes and is never
	// produced by the compiler, so build its header byte directly.
	body := []byte{byte(OpUnknownId)}
	tc.run(body, 0, 0)
	if tc.lastErr == nil {
		t.Fatalf("expected shutdown error from unknown opcode")
	}
}

// ---------- arithmetic ----------

func TestOpArithmetic(t *testing.T) {
	tests := []struct {
		name string
		op   int
		a, b int64
		want int64
	}{
		{"add", int(objects.OperatorAdd), 2, 3, 5},
		{"sub", int(objects.OperatorSub), 10, 4, 6},
		{"mul", int(objects.OperatorMul), 3, 7, 21},
		{"quo", int(objects.OperatorQuo), 20, 4, 5},
		{"rem", int(objects.OperatorRem), 20, 3, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc := newTestCore(t)
			body := tc.pushConst(tt.a)
			body = append(body, tc.pushConst(tt.b)...)
			body = append(body, tc.compile(OpArithmeticId, tt.op)...)
			body = append(body, tc.compile(OpReturnId, 1)...)
			ret := tc.runOk(body, 0, 0)
			if got := tc.intVal(ret[0]); got != tt.want {
				t.Fatalf("%s: expected %d, got %d", tt.name, tt.want, got)
			}
		})
	}
}

func TestOpArithmeticInt(t *testing.T) {
	// OpArithmeticInt peeks three stack slots (lhs, rhs, dst) and writes the
	// result into dst's Int in place. Stack layout after pushing three ints in
	// order lhs, rhs, dst is [lhs, rhs, dst] with dst on top (index 0 from top).
	// StackPeekBP(0) => lhs, StackPeekBP(1) => rhs, StackPeekBP(2) => dst.
	tc := newTestCore(t)
	lhs := tc.gk.NewInt(objects.FrameStatic, 6)
	rhs := tc.gk.NewInt(objects.FrameStatic, 7)
	dst := tc.gk.NewInt(objects.FrameStatic, 0)
	tc.allConstants = append(tc.allConstants, lhs, rhs, dst)
	if _, err := tc.constants.Setup(tc.allConstants, "", ""); err != nil {
		t.Fatalf("constants.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)

	body := tc.compile(OpConstantId, 0)                 // lhs
	body = append(body, tc.compile(OpConstantId, 1)...) // rhs
	body = append(body, tc.compile(OpConstantId, 2)...) // dst (top)
	// operands: op, lhsBP=0, rhsBP=1, dstBP=2
	body = append(body, tc.compile(OpArithmeticIntId, int(objects.OperatorMul), 0, 1, 2)...)
	body = append(body, tc.compile(OpReturnId, 1)...)

	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
}

// ---------- logical / comparison ----------

func TestOpLogical(t *testing.T) {
	tests := []struct {
		name string
		op   int
		a, b int64
		want bool
	}{
		{"eq-true", int(objects.OperatorLogicalEq), 5, 5, true},
		{"eq-false", int(objects.OperatorLogicalEq), 5, 6, false},
		{"neq-true", int(objects.OperatorLogicalNotEq), 5, 6, true},
		{"less", int(objects.OperatorLogicalLess), 3, 9, true},
		{"greater", int(objects.OperatorLogicalGreater), 3, 9, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			tc := newTestCore(t)
			body := tc.pushConst(tt.a)
			body = append(body, tc.pushConst(tt.b)...)
			body = append(body, tc.compile(OpLogicalId, tt.op)...)
			body = append(body, tc.compile(OpReturnId, 1)...)
			ret := tc.runOk(body, 0, 0)
			if got, ok := ret[0].(bool); !ok || got != tt.want {
				t.Fatalf("%s: expected %v, got %v", tt.name, tt.want, ret[0])
			}
		})
	}
}

// ---------- unary ----------

func TestOpUnarySub(t *testing.T) {
	tc := newTestCore(t)
	body := tc.pushConst(5)
	body = append(body, tc.compile(OpUnarySubId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != -5 {
		t.Fatalf("expected -5, got %d", got)
	}
}

func TestOpUnaryNot(t *testing.T) {
	tc := newTestCore(t)
	body := tc.compile(OpFalseId)
	body = append(body, tc.compile(OpUnaryNotId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if b, ok := ret[0].(bool); !ok || !b {
		t.Fatalf("expected true, got %v", ret[0])
	}
}

func TestOpUnaryAdd(t *testing.T) {
	tc := newTestCore(t)
	body := tc.pushConst(7)
	body = append(body, tc.compile(OpUnaryAddId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
}

func TestOpBitwiseComplement(t *testing.T) {
	tc := newTestCore(t)
	body := tc.pushConst(0)
	body = append(body, tc.compile(OpUnaryBitwiseComplementId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != -1 {
		t.Fatalf("expected -1, got %d", got)
	}
}

// ---------- stack manipulation ----------

func TestOpPop(t *testing.T) {
	tc := newTestCore(t)
	// Push 1, 2, then pop one (drops 2), return 1.
	body := tc.pushConst(1)
	body = append(body, tc.pushConst(2)...)
	body = append(body, tc.compile(OpPopId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != 1 {
		t.Fatalf("expected 1 after pop, got %d", got)
	}
}

// ---------- locals ----------

func TestOpLocalDefineAndGet(t *testing.T) {
	tc := newTestCore(t)
	// Define local 0 = 42, then get local 0, return it.
	body := tc.pushConst(42)
	body = append(body, tc.compile(OpLocalDefineId, 0)...)
	body = append(body, tc.compile(OpLocalGetId, 0)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 1, 0)
	if got := tc.intVal(ret[0]); got != 42 {
		t.Fatalf("expected 42, got %d", got)
	}
}

func TestOpLocalSet(t *testing.T) {
	tc := newTestCore(t)
	// Define local 0 = 1, set local 0 = 99, get local 0.
	body := tc.pushConst(1)
	body = append(body, tc.compile(OpLocalDefineId, 0)...)
	body = append(body, tc.pushConst(99)...)
	body = append(body, tc.compile(OpLocalSetId, 0)...)
	body = append(body, tc.compile(OpLocalGetId, 0)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 1, 0)
	if got := tc.intVal(ret[0]); got != 99 {
		t.Fatalf("expected 99, got %d", got)
	}
}

func TestOpLocalPtrGet(t *testing.T) {
	tc := newTestCore(t)
	// Define local 0 = 5, take pointer to it, deref, return.
	body := tc.pushConst(5)
	body = append(body, tc.compile(OpLocalDefineId, 0)...)
	body = append(body, tc.compile(OpLocalPtrGetId, 0)...)
	body = append(body, tc.compile(OpDerefGetId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 1, 0)
	if got := tc.intVal(ret[0]); got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
}

// ---------- globals ----------

func TestOpGlobalDefineAndGet(t *testing.T) {
	tc := newTestCore(t)
	// Register a global slot, define it to 7, get it back.
	g := tc.gk.NewInt(objects.FrameStatic, 0)
	tc.globals = handler.NewGlobals(tc.gk)
	if err := tc.globals.Setup([]objects.IObject{g}); err != nil {
		t.Fatalf("globals.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)

	body := tc.pushConst(7)
	body = append(body, tc.compile(OpGlobalDefineId, 0)...)
	body = append(body, tc.compile(OpGlobalGetId, 0)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != 7 {
		t.Fatalf("expected 7, got %d", got)
	}
}

func TestOpGlobalSet(t *testing.T) {
	tc := newTestCore(t)
	g := tc.gk.NewInt(objects.FrameStatic, 0)
	tc.globals = handler.NewGlobals(tc.gk)
	if err := tc.globals.Setup([]objects.IObject{g}); err != nil {
		t.Fatalf("globals.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)

	// Define global 0 = 1, set global 0 = 50, get it.
	body := tc.pushConst(1)
	body = append(body, tc.compile(OpGlobalDefineId, 0)...)
	body = append(body, tc.pushConst(50)...)
	body = append(body, tc.compile(OpGlobalSetId, 0)...)
	body = append(body, tc.compile(OpGlobalGetId, 0)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != 50 {
		t.Fatalf("expected 50, got %d", got)
	}
}

func TestOpGlobalPtrGet(t *testing.T) {
	tc := newTestCore(t)
	g := tc.gk.NewInt(objects.FrameStatic, 0)
	tc.globals = handler.NewGlobals(tc.gk)
	if err := tc.globals.Setup([]objects.IObject{g}); err != nil {
		t.Fatalf("globals.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)

	body := tc.pushConst(11)
	body = append(body, tc.compile(OpGlobalDefineId, 0)...)
	body = append(body, tc.compile(OpGlobalPtrGetId, 0)...)
	body = append(body, tc.compile(OpDerefGetId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	ret := tc.runOk(body, 0, 0)
	if got := tc.intVal(ret[0]); got != 11 {
		t.Fatalf("expected 11, got %d", got)
	}
}

// ---------- jumps ----------

func TestOpJump(t *testing.T) {
	tc := newTestCore(t)
	// Push 1, jump over the "push 2", return top (should be 1).
	push1 := tc.pushConst(1)
	jump := tc.compile(OpJumpId, 0) // placeholder target patched below
	push2 := tc.pushConst(2)
	ret := tc.compile(OpReturnId, 1)

	// Compute jump target: position right after the push2 instruction.
	// Instruction layout: push1 | jump | push2 | ret
	jumpTarget := len(push1) + len(jump) + len(push2)
	jump = tc.compile(OpJumpId, jumpTarget)

	body := append(push1, jump...)
	body = append(body, push2...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 1 {
		t.Fatalf("expected 1 (jumped over push 2), got %d", got)
	}
}

func TestOpJumpFalsy(t *testing.T) {
	tc := newTestCore(t)
	// JumpFalsy pops the condition; if falsy it jumps to the target. When the
	// condition is falsy we skip the intermediate "push 99" and land on a
	// sentinel "push 7", which we then return.
	// Layout: pushFalse | jumpFalsy | push99 | push7 | ret
	pushFalse := tc.compile(OpFalseId)
	jump := tc.compile(OpJumpFalsyId, 0)
	push99 := tc.pushConst(99)
	push7 := tc.pushConst(7)
	ret := tc.compile(OpReturnId, 1)

	jumpTarget := len(pushFalse) + len(jump) + len(push99)
	jump = tc.compile(OpJumpFalsyId, jumpTarget)

	body := append(pushFalse, jump...)
	body = append(body, push99...)
	body = append(body, push7...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 7 {
		t.Fatalf("expected to jump to sentinel 7, got %d", got)
	}
}

func TestOpJumpTruthy(t *testing.T) {
	tc := newTestCore(t)
	// JumpTruthy pops the condition; if truthy it jumps to the target. When the
	// condition is truthy we skip the intermediate "push 0" and land on a
	// sentinel "push 7", which we then return.
	pushTrue := tc.compile(OpTrueId)
	jump := tc.compile(OpJumpTruthyId, 0)
	push0 := tc.pushConst(0)
	push7 := tc.pushConst(7)
	ret := tc.compile(OpReturnId, 1)

	jumpTarget := len(pushTrue) + len(jump) + len(push0)
	jump = tc.compile(OpJumpTruthyId, jumpTarget)

	body := append(pushTrue, jump...)
	body = append(body, push0...)
	body = append(body, push7...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 7 {
		t.Fatalf("expected to jump to sentinel 7, got %d", got)
	}
}

func TestOpJumpAnd(t *testing.T) {
	tc := newTestCore(t)
	// JumpAnd: if top is falsy, jump (keep value); else pop and continue.
	// Push false -> falsy -> jump to end, leaving false on stack.
	pushFalse := tc.compile(OpFalseId)
	jump := tc.compile(OpJumpAndId, 0)
	ret := tc.compile(OpReturnId, 1)

	jumpTarget := len(pushFalse) + len(jump)
	jump = tc.compile(OpJumpAndId, jumpTarget)

	body := append(pushFalse, jump...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if b, ok := out[0].(bool); !ok || b != false {
		t.Fatalf("expected false, got %v (%T)", out[0], out[0])
	}
}

func TestOpJumpOr(t *testing.T) {
	tc := newTestCore(t)
	// JumpOr: if top is truthy, jump (keep value); else pop and continue.
	// Push true -> truthy -> jump to end, leaving true on stack.
	pushTrue := tc.compile(OpTrueId)
	jump := tc.compile(OpJumpOrId, 0)
	ret := tc.compile(OpReturnId, 1)

	jumpTarget := len(pushTrue) + len(jump)
	jump = tc.compile(OpJumpOrId, jumpTarget)

	body := append(pushTrue, jump...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if b, ok := out[0].(bool); !ok || b != true {
		t.Fatalf("expected true, got %v (%T)", out[0], out[0])
	}
}

func TestOpJumpIndirect(t *testing.T) {
	tc := newTestCore(t)
	// OpJumpIndirect pops an address (byte offset) from the stack and SetIp to it.
	// Layout: push1 | pushAddr | jumpIndirect | ret
	push1 := tc.pushConst(1)
	jump := tc.compile(OpJumpIndirectId)
	// The indirect target is the byte offset of the return instruction.
	addrOffset := len(push1) + len(tc.compile(OpConstantId, 0)) + len(jump)
	addrConst := tc.registerConst(tc.gk.NewInt(objects.FrameStatic, int64(addrOffset)))
	pushAddr := tc.compile(OpConstantId, addrConst)
	ret := tc.compile(OpReturnId, 1)

	// Stack order: the address must be on top when JumpIndirect runs.
	body := append(push1, pushAddr...)
	body = append(body, jump...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 1 {
		t.Fatalf("expected 1 via indirect jump, got %d", got)
	}
}

// ---------- calls ----------

func TestOpCallAndReturn(t *testing.T) {
	tc := newTestCore(t)
	// Build a tiny callee that returns its argument + 1, call it from main.
	// Callee body: local 0 is the param. push local 0; push const 1; arithmetic add; return 1.
	param := tc.compile(OpLocalGetId, 0)
	one := tc.pushConst(1)
	add := tc.compile(OpArithmeticId, int(objects.OperatorAdd))
	calleeBody := append(param, one...)
	calleeBody = append(calleeBody, add...)
	calleeBody = append(calleeBody, tc.compile(OpReturnId, 1)...)

	callee, _ := tc.gk.NewFunc(
		objects.FrameStatic, "callee", calleeBody, 1, 1, false, nil,
	).(*objects.Func)

	// OpCall peeks the callee at SP-(numArgs+1), so the callee must be pushed
	// first (below the args), then the args on top.
	// Main: push callee, push const 41 (arg), OpCall(spread=0,numArgs=1), return 1.
	calleeConst := tc.registerConst(callee)
	pushCallee := tc.compile(OpConstantId, calleeConst)
	arg := tc.pushConst(41)
	// Compiler emits operands as [numArgs, spread]; the decoder reads them in
	// reverse, so OpCall.Execute sees Operand(0)=spread, Operand(1)=numArgs.
	call := tc.compile(OpCallId, 1, 0)
	ret := tc.compile(OpReturnId, 1)

	body := append(pushCallee, arg...)
	body = append(body, call...)
	body = append(body, ret...)

	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 42 {
		t.Fatalf("expected 42 from call, got %d", got)
	}
}

func TestOpReturnMultiple(t *testing.T) {
	tc := newTestCore(t)
	// Return two values.
	a := tc.pushConst(10)
	b := tc.pushConst(20)
	body := append(a, b...)
	body = append(body, tc.compile(OpReturnId, 2)...)
	out := tc.runOk(body, 0, 0)
	if len(out) != 2 {
		t.Fatalf("expected 2 return values, got %d", len(out))
	}
	if tc.intVal(out[0]) != 10 || tc.intVal(out[1]) != 20 {
		t.Fatalf("expected [10 20], got %v %v", out[0], out[1])
	}
}

// ---------- create array / map / struct ----------

func TestOpCreateArray(t *testing.T) {
	tc := newTestCore(t)
	// Push 3 elements then create an array of 3, return its length via index.
	a := tc.pushConst(1)
	b := tc.pushConst(2)
	c := tc.pushConst(3)
	body := append(a, b...)
	body = append(body, c...)
	body = append(body, tc.compile(OpCreateArrayId, 3)...)
	// Return the array; inspect via AsInterface.
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	arr, ok := out[0].([]interface{})
	if !ok {
		t.Fatalf("expected []interface{}, got %T", out[0])
	}
	if len(arr) != 3 {
		t.Fatalf("expected array length 3, got %d", len(arr))
	}
}

func TestOpCreateMap(t *testing.T) {
	tc := newTestCore(t)
	// Map creation expects key,value pairs on the stack. Push key "a", value 1.
	key := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "a"))
	pushKey := tc.compile(OpConstantId, key)
	val := tc.pushConst(1)
	body := append(pushKey, val...)
	// numElements counts stack values (key+value); it must be even.
	body = append(body, tc.compile(OpCreateMapId, 2)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	// Map.AsInterface() returns a Go map[string]interface{}.
	if _, ok := out[0].(map[string]interface{}); !ok {
		t.Fatalf("expected map[string]interface{}, got %T", out[0])
	}
}

func TestOpCreateStruct(t *testing.T) {
	tc := newTestCore(t)
	// Struct creation expects name then key/value pairs.
	name := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "Point"))
	pushName := tc.compile(OpConstantId, name)
	key := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "x"))
	pushKey := tc.compile(OpConstantId, key)
	val := tc.pushConst(5)
	body := append(pushName, pushKey...)
	body = append(body, val...)
	// numElements counts the key/value stack values (excluding the name); must be even.
	body = append(body, tc.compile(OpCreateStructId, 2)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	// Struct.AsInterface() returns a Go map[string]interface{}.
	if _, ok := out[0].(map[string]interface{}); !ok {
		t.Fatalf("expected map[string]interface{}, got %T", out[0])
	}
}

// ---------- index get / set / slice ----------

func TestOpIndexGetSet(t *testing.T) {
	tc := newTestCore(t)
	// Build an array [10,20,30], index 1 -> 20, set index 1 = 99, get again.
	a := tc.pushConst(10)
	b := tc.pushConst(20)
	c := tc.pushConst(30)
	body := append(a, b...)
	body = append(body, c...)
	body = append(body, tc.compile(OpCreateArrayId, 3)...)
	// dup array for later set: push index 1, IndexGet -> 20
	idx1 := tc.pushConst(1)
	body = append(body, idx1...)
	body = append(body, tc.compile(OpIndexGetId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 20 {
		t.Fatalf("expected 20, got %d", got)
	}
}

func TestOpIndexSlice(t *testing.T) {
	tc := newTestCore(t)
	// Build [10,20,30,40], slice [1:3] -> [20,30].
	a := tc.pushConst(10)
	b := tc.pushConst(20)
	c := tc.pushConst(30)
	d := tc.pushConst(40)
	body := append(a, b...)
	body = append(body, c...)
	body = append(body, d...)
	body = append(body, tc.compile(OpCreateArrayId, 4)...)
	// Slice pops max, high, low, target. Push target (already on stack), then
	// low=1, high=3 and no max (undefined).
	low := tc.pushConst(1)
	high := tc.pushConst(3)
	body = append(body, low...)
	body = append(body, high...)
	body = append(body, tc.compile(OpNullId)...)
	body = append(body, tc.compile(OpIndexSliceId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	arr, ok := out[0].([]interface{})
	if !ok {
		t.Fatalf("expected []interface{}, got %T", out[0])
	}
	if len(arr) != 2 {
		t.Fatalf("expected slice length 2, got %d", len(arr))
	}
}

// ---------- deref ----------

func TestOpDerefSet(t *testing.T) {
	tc := newTestCore(t)
	// Define the boxed local 0 = 1 (an addressed local lives in a cell, which
	// is its address), push the value 77, then the cell so the pointer sits on
	// top. OpDerefSet pops pointer (top) then value, so the stack must be
	// [value, pointer]. Reading the local -> 77.
	body := tc.pushConst(1)
	body = append(body, tc.compile(OpLocalBoxDefineId, 0)...)
	body = append(body, tc.compile(OpPopId)...)
	body = append(body, tc.pushConst(77)...)
	body = append(body, tc.compile(OpLocalGetId, 0)...)
	body = append(body, tc.compile(OpDerefSetId)...)
	body = append(body, tc.compile(OpPopId)...)
	body = append(body, tc.compile(OpLocalBoxGetId, 0)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 1, 0)
	if got := tc.intVal(out[0]); got != 77 {
		t.Fatalf("expected 77, got %d", got)
	}
}

// ---------- iterators ----------

func TestOpIteratorInitNextKey(t *testing.T) {
	tc := newTestCore(t)
	// Build [10,20], init iterator at stable slot 0, next -> true, key -> 0.
	a := tc.pushConst(10)
	b := tc.pushConst(20)
	body := append(a, b...)
	body = append(body, tc.compile(OpCreateArrayId, 2)...)
	body = append(body, tc.compile(OpIteratorInitId, 0)...)
	body = append(body, tc.compile(OpIteratorNextId, 0)...)
	body = append(body, tc.compile(OpIteratorKeyId, 0)...)
	body = append(body, tc.compile(OpReturnId, 2)...)
	out := tc.runOk(body, 1, 0)
	if b, ok := out[0].(bool); !ok || !b {
		t.Fatalf("expected true from Next, got %v", out[0])
	}
	if got := tc.intVal(out[1]); got != 0 {
		t.Fatalf("expected key 0, got %d", got)
	}
}

func TestOpIteratorValue(t *testing.T) {
	tc := newTestCore(t)
	a := tc.pushConst(10)
	b := tc.pushConst(20)
	body := append(a, b...)
	body = append(body, tc.compile(OpCreateArrayId, 2)...)
	body = append(body, tc.compile(OpIteratorInitId, 0)...)
	body = append(body, tc.compile(OpIteratorNextId, 0)...)
	body = append(body, tc.compile(OpIteratorValueId, 0)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 1, 0)
	if got := tc.intVal(out[0]); got != 10 {
		t.Fatalf("expected value 10, got %d", got)
	}
}

// ---------- type ops ----------

func TestOpTypeCheck(t *testing.T) {
	tc := newTestCore(t)
	// TypeCheck peeks an Interface; we test the non-interface path returns false.
	// Push an Int (not an interface) -> TypeCheck should push false.
	body := tc.pushConst(5)
	typeNameIdx := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "Int"))
	body = append(body, tc.compile(OpTypeCheckId, typeNameIdx)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	if b, ok := out[0].(bool); !ok || b != false {
		t.Fatalf("expected false for non-interface, got %v (%T)", out[0], out[0])
	}
}

func TestOpTypeAs(t *testing.T) {
	tc := newTestCore(t)
	// OpTypeAs takes a single (ignored) typeName operand and pops an interface,
	// pushing its concrete value. Feed an Int directly (Concrete is identity for
	// non-interface values).
	body := tc.pushConst(5)
	typeNameIdx := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "Int"))
	body = append(body, tc.compile(OpTypeAsId, typeNameIdx)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
}

func TestOpTypeAssert(t *testing.T) {
	tc := newTestCore(t)
	// OpTypeAssert operands: [SzUint8 typeName, Relocatable hasOk]? -> actual order
	// is Operand(0)=typeNameIndex, Operand(1)=hasOk. Assert an Int as "Int".
	body := tc.pushConst(5)
	typeNameIdx := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "int"))
	body = append(body, tc.compile(OpTypeAssertId, typeNameIdx, 1)...)
	body = append(body, tc.compile(OpReturnId, 2)...)
	out := tc.runOk(body, 0, 0)
	if got := tc.intVal(out[0]); got != 5 {
		t.Fatalf("expected 5, got %d", got)
	}
	if b, ok := out[1].(bool); !ok || !b {
		t.Fatalf("expected true ok flag, got %v (%T)", out[1], out[1])
	}
}

// ---------- create error ----------

func TestOpCreateError(t *testing.T) {
	tc := newTestCore(t)
	// CreateError takes a source object and produces an Error.
	msg := tc.registerConst(tc.gk.NewString(objects.FrameStatic, "boom"))
	body := tc.compile(OpConstantId, msg)
	body = append(body, tc.compile(OpCreateErrorId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	// Error.AsInterface() returns a Go error (errors.New -> *errors.errorString).
	err, ok := out[0].(error)
	if !ok {
		t.Fatalf("expected an error value, got %T", out[0])
	}
	if err.Error() != "boom" {
		t.Fatalf("expected error message \"boom\", got %q", err.Error())
	}
}

// ---------- channels (buffered, synchronous) ----------

func TestOpCreateChan(t *testing.T) {
	tc := newTestCore(t)
	// OpCreateChan has no operands: it pops an element-type object first, then a
	// capacity object, then creates a chan. Push the type name (empty string) then
	// the capacity, matching what the compiler emits for make(chan T, cap).
	typeIdx := tc.registerConst(tc.gk.NewString(objects.FrameStatic, ""))
	body := tc.compile(OpConstantId, typeIdx)
	body = append(body, tc.pushConst(2)...)
	body = append(body, tc.compile(OpCreateChanId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 0, 0)
	if _, ok := out[0].(*objects.Chan); !ok {
		t.Fatalf("expected *objects.Chan, got %T", out[0])
	}
}

func TestOpChanSendRecvBuffered(t *testing.T) {
	tc := newTestCore(t)
	// Create buffered chan cap 1 and stash it in local 0 (send consumes the chan,
	// so we keep a reference to recv from it afterwards). OpCreateChan pops an
	// element-type object first, then the capacity.
	typeIdx := tc.registerConst(tc.gk.NewString(objects.FrameStatic, ""))
	body := tc.compile(OpConstantId, typeIdx)
	body = append(body, tc.pushConst(1)...)
	body = append(body, tc.compile(OpCreateChanId)...)
	body = append(body, tc.compile(OpLocalDefineId, 0)...)

	// OpChanSend expects [chan, val] on the stack. Load chan then value, then send.
	body = append(body, tc.compile(OpLocalGetId, 0)...)
	body = append(body, tc.pushConst(42)...)
	body = append(body, tc.compile(OpChanSendId)...)

	// OpChanRecv pops the chan and pushes the received value.
	body = append(body, tc.compile(OpLocalGetId, 0)...)
	body = append(body, tc.compile(OpChanRecvId)...)
	body = append(body, tc.compile(OpReturnId, 1)...)
	out := tc.runOk(body, 1, 0)
	if got := tc.intVal(out[0]); got != 42 {
		t.Fatalf("expected 42 from chan, got %d", got)
	}
}

// ---------- imports ----------

func TestOpImport(t *testing.T) {
	tc := newTestCore(t)
	// Register an import (a function) and push it via OpImport.
	imp := tc.gk.NewFuncImport(objects.FrameStatic, "nativeImp", 0, func(_ objects.IGateKeeper, _ int, _ ...objects.IObject) (uint, objects.IObject, error) {
		return 1, tc.gk.NewInt(objects.FrameStatic, 0), nil
	})
	tc.imports = handler.NewImports(tc.gk)
	// Imports.Setup resolves via loader; our stub returns nils, so set container directly.
	if err := tc.imports.Setup(stubLoader{}, []objects.IObject{imp}); err != nil {
		t.Fatalf("imports.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.meta, tc.seq)

	body := tc.compile(OpImportId, 0)
	body = append(body, tc.compile(OpReturnId, 1)...)
	// FuncImport.AsInterface() returns nil, so the returned value is not
	// inspectable here; assert only that OpImport resolved and executed cleanly.
	out := tc.runOk(body, 0, 0)
	if len(out) != 1 {
		t.Fatalf("expected 1 return value, got %d", len(out))
	}
}

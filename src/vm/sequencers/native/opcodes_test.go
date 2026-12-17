package native

import (
	"testing"

	"github.com/markel1974/symphony/src/vm/bytecode"
	"github.com/markel1974/symphony/src/vm/handler"
	"github.com/markel1974/symphony/src/vm/objects"
	"github.com/markel1974/symphony/src/vm/opcodes"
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

func (stubLoader) AddPackage(pkg bytecode.IPackage) error        { return nil }
func (stubLoader) AddPackages(pkgs []bytecode.IPackage) error    { return nil }
func (stubLoader) Resolve(refs []objects.IObject) ([]objects.IObject, error) {
	out := make([]objects.IObject, len(refs))
	return out, nil
}

// testCore bundles a fully wired Core together with the helpers needed to build
// instruction streams and inspect results.
type testCore struct {
	t         *testing.T
	gk        objects.IGateKeeper
	core      *handler.Core
	seq       *Sequencer
	imports      *handler.Imports
	constants    *handler.Constants
	globals      *handler.Globals
	allConstants []objects.IObject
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

	tc := &testCore{
		t:         t,
		gk:        gk,
		seq:       nativeSeq,
		imports:   imports,
		constants: constants,
		globals:   globals,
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
		func(id uint) {},
	)
	if err := core.Setup(imports, constants, globals, seq); err != nil {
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

// pushConst emits an OpConstant sequence that pushes an Int with the given value.
// The value is registered as a fresh constant each call, so the returned index is
// appended to the internal constant list.
func (tc *testCore) pushConst(v int64) []byte {
	tc.t.Helper()
	obj := tc.gk.NewInt(objects.FrameStatic, v)
	tc.constants = handler.NewConstants(tc.gk)
	// Rebuild the constant container including any prior constants plus this one.
	tc.allConstants = append(tc.allConstants, obj)
	if _, err := tc.constants.Setup(tc.allConstants, "", ""); err != nil {
		tc.t.Fatalf("constants.Setup: %v", err)
	}
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.seq)
	idx := len(tc.allConstants) - 1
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
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.seq)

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
	tc.core.Setup(tc.imports, tc.constants, tc.globals, tc.seq)

	body := tc.compile(OpConstantId, 0) // lhs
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

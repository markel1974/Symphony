package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpArrayFix)
}

// OpArrayFix pops the zero value of the element type and turns the array
// below it into a Go array of n elements (operand), padded with zero values.
type OpArrayFix struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpArrayFix creates the executor of the OpArrayFix opcode.
func NewOpArrayFix() handler.IOpExecutor {
	return &OpArrayFix{
		opcode: opcodes.NewOpcode(OpArrayFixId, []opcodes.OperandFeature{opcodes.SzUint32}, "OpArrayFix"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpArrayFix) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpArrayFix) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpArrayFix) Execute(decoder *handler.Decoder) {
	n := decoder.Operand(0)
	zero := op.vm.StackPop()
	a, ok := op.vm.StackPeek().(*objects.Array)
	if !ok {
		op.vm.Shutdown(fmt.Errorf("array expected, found %s", op.vm.StackPeek().TypeName()))
		return
	}
	a.MakeFixed(op.vm.FrameId(), n, zero)
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpArrayFix) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

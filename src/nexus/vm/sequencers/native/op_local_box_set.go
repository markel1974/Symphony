package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpLocalBoxSet)
}

// OpLocalBoxSet: OpLocalBoxSet stores the value on top of the stack in the cell of a boxed local, shared with closures and pointers; the value stays on the stack.
type OpLocalBoxSet struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpLocalBoxSet creates the executor of the OpLocalBoxSet opcode (operand: local index).
func NewOpLocalBoxSet() handler.IOpExecutor {
	operands := []opcodes.OperandFeature{opcodes.SzUint16}
	return &OpLocalBoxSet{
		opcode: opcodes.NewOpcode(OpLocalBoxSetId, operands, "OpLocalBoxSet"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpLocalBoxSet) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpLocalBoxSet) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpLocalBoxSet) Execute(decoder *handler.Decoder) {
	localIndex := decoder.Operand(0)
	val := op.vm.StackPeek()
	if cell, ok := op.vm.StackPeekBP(uint(localIndex)).(*objects.ObjectPointer); ok {
		op.vm.Factory().SetPointer(cell, val)
		return
	}
	op.vm.Shutdown(fmt.Errorf("local %d is not a cell", localIndex))
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpLocalBoxSet) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

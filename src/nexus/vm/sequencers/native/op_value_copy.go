package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpValueCopy)
}

// OpValueCopy replaces a struct on top of the stack with its value copy (Go
// assignment semantics); any other value is left as is.
type OpValueCopy struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpValueCopy creates the executor of the OpValueCopy opcode (no operands).
func NewOpValueCopy() handler.IOpExecutor {
	return &OpValueCopy{
		opcode: opcodes.NewOpcode(OpValueCopyId, _noOperands, "OpValueCopy"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpValueCopy) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpValueCopy) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpValueCopy) Execute(_ *handler.Decoder) {
	if s, ok := op.vm.StackPeek().(*objects.Struct); ok {
		op.vm.StackSetSP(1, s.ValueCopy(op.vm.FrameId()))
	}
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpValueCopy) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

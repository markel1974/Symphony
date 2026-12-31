package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpZeroValue)
}

// OpZeroValue pops the zero value of an element type and gives it to the map
// (returned for a missing key) or the slice (its unset elements, make([]T, n)) below it.
type OpZeroValue struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpZeroValue creates the executor of the OpZeroValue opcode.
func NewOpZeroValue() handler.IOpExecutor {
	return &OpZeroValue{
		opcode: opcodes.NewOpcode(OpZeroValueId, _noOperands, "OpZeroValue"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpZeroValue) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpZeroValue) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpZeroValue) Execute(_ *handler.Decoder) {
	zero := op.vm.StackPop()
	switch c := op.vm.StackPeek().(type) {
	case *objects.Map:
		c.SetZero(zero)
	case *objects.Array:
		c.FillZero(op.vm.FrameId(), zero)
	}
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpZeroValue) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

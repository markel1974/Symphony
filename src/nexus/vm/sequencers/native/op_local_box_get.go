package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpLocalBoxGet)
}

// OpLocalBoxGet: OpLocalBoxGet pushes the value held by the cell of a boxed local.
type OpLocalBoxGet struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpLocalBoxGet creates the executor of the OpLocalBoxGet opcode (operand: local index).
func NewOpLocalBoxGet() handler.IOpExecutor {
	operands := []opcodes.OperandFeature{opcodes.SzUint16}
	return &OpLocalBoxGet{
		opcode: opcodes.NewOpcode(OpLocalBoxGetId, operands, "OpLocalBoxGet"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpLocalBoxGet) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpLocalBoxGet) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpLocalBoxGet) Execute(decoder *handler.Decoder) {
	localIndex := decoder.Operand(0)
	op.vm.StackPush(localValue(op.vm.StackPeekBP(uint(localIndex))))
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpLocalBoxGet) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

// localValue returns the value of a local slot: the content of the cell for
// a boxed local, the slot itself otherwise.
func localValue(slot objects.IObject) objects.IObject {
	if cell, ok := slot.(*objects.ObjectPointer); ok {
		return *cell.Value()
	}
	return slot
}

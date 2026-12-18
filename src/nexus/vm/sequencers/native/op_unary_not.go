package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpUnaryNot)
}

// OpUnaryNot represents the logical NOT (!) operation opcode in the virtual machine's instruction set.
type OpUnaryNot struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpUnaryNot creates a new instance of OpUnaryNot, representing a logical NOT operation (!).
func NewOpUnaryNot() handler.IOpExecutor {
	operands := _noOperands
	return &OpUnaryNot{
		opcode: opcodes.NewOpcode(OpUnaryNotId, operands, "OpUnaryNot"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpUnaryNot) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind initializes the instance by casting the provided Core to IVMFullAccess and storing it.
// Returns an error if the Core does not implement the required interface.
func (op *OpUnaryNot) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute performs a logical NOT operation on the operand at the top of the stack, pushing the result back onto the stack.
func (op *OpUnaryNot) Execute(_ *handler.Decoder) {
	operand := op.vm.StackPop()
	var val objects.IObject
	if operand.Falsy() {
		val = op.vm.Factory().TrueValue()
	} else {
		val = op.vm.Factory().FalseValue()
	}
	op.vm.StackPush(val)
}

// Compile generates the compiled representation of the OpUnaryNot operation or returns an unimplemented error.
func (op *OpUnaryNot) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

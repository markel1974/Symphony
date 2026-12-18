package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpLocalGet)
}

// OpLocalGet represents an operation to retrieve a local variable from the stack using its index.
type OpLocalGet struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpLocalGet creates a new OpLocalGet instance and initializes it with details for the OpLocalGet opcode.
func NewOpLocalGet() handler.IOpExecutor {
	operands := []opcodes.OperandFeature{opcodes.SzUint16}
	return &OpLocalGet{
		opcode: opcodes.NewOpcode(OpLocalGetId, operands, "OpLocalGet"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpLocalGet) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind initializes the instance by casting the provided Core to IVMFullAccess and storing it.
// Returns an error if the Core does not implement the required interface.
func (op *OpLocalGet) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute retrieves a local variable from the current frame's base pointer and pushes it onto the stack.
func (op *OpLocalGet) Execute(decoder *handler.Decoder) {
	localIndex := decoder.Operand(0)
	val := op.vm.StackPeekBP(uint(localIndex))
	op.vm.StackPush(val)
}

// Compile generates the compiled representation of the OpLocalGet operation or returns an unimplemented error.
func (op *OpLocalGet) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

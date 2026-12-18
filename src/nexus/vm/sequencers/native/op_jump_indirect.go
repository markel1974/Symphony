package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

// init initializes the package by registering the OpJumpIndirect operation with the sequencer system.
func init() {
	SequencerRegister(NewOpJumpIndirect)
}

// OpJumpIndirect is a bytecode operation that performs an indirect jump to an address popped from the Core stack.
// It adjusts the instruction pointer (IP) to the target address minus one after popping it from the stack.
// The instruction supports Core implementations providing full access through the IVMFullAccess interface.
type OpJumpIndirect struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpJumpIndirect creates an `OpJumpIndirect` executor for handling indirect jump instructions in the virtual machine.
// It requires a handler.IVM instance and a bytecode.Opcodes reference. Returns an error if the vm does not implement IVMFullAccess.
func NewOpJumpIndirect() handler.IOpExecutor {
	operands := _noOperands
	return &OpJumpIndirect{
		opcode: opcodes.NewOpcode(OpJumpIndirectId, operands, "OpJumpIndirect"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpJumpIndirect) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind initializes the instance by casting the provided Core to IVMFullAccess and storing it.
// Returns an error if the Core does not implement the required interface.
func (op *OpJumpIndirect) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute performs an indirect jump by popping an address from the stack and setting the instruction pointer to it.
func (op *OpJumpIndirect) Execute(_ *handler.Decoder) {
	addrObj := op.vm.StackPop()
	addr := addrObj.AsInt64()
	op.vm.SetIp(uint(addr))
}

// Compile generates the compiled representation of the OpJumpIndirect operation or returns an unimplemented error.
func (op *OpJumpIndirect) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

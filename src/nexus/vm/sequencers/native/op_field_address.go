package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpFieldAddress)
}

// OpFieldAddress pops a field name and a struct (or a pointer to one) and
// pushes the address of the field (&s.f), see objects.Struct.FieldAddress.
type OpFieldAddress struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpFieldAddress creates the executor of the OpFieldAddress opcode (no operands).
func NewOpFieldAddress() handler.IOpExecutor {
	return &OpFieldAddress{
		opcode: opcodes.NewOpcode(OpFieldAddressId, _noOperands, "OpFieldAddress"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpFieldAddress) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpFieldAddress) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpFieldAddress) Execute(_ *handler.Decoder) {
	key := op.vm.StackPop()
	target := op.vm.StackPop()
	if ptr, ok := target.(*objects.ObjectPointer); ok {
		target = *ptr.Value()
	}
	s, ok := target.(*objects.Struct)
	if !ok {
		op.vm.Shutdown(fmt.Errorf("cannot take the address of field '%s' of a %s", key.AsString(), target.TypeName()))
		return
	}
	op.vm.StackPush(s.FieldAddress(key.AsString()))
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpFieldAddress) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

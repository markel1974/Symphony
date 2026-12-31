package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpElementAddress)
}

// OpElementAddress pops an index and a slice or array (or a pointer to one) and
// pushes the address of the element, &a[i] (see objects.Array.ElementAddress).
type OpElementAddress struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpElementAddress creates the executor of the OpElementAddress opcode.
func NewOpElementAddress() handler.IOpExecutor {
	return &OpElementAddress{
		opcode: opcodes.NewOpcode(OpElementAddressId, _noOperands, "OpElementAddress"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpElementAddress) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpElementAddress) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpElementAddress) Execute(_ *handler.Decoder) {
	index := op.vm.StackPop()
	container := op.vm.StackPop()
	if ptr, ok := container.(*objects.ObjectPointer); ok {
		container = *ptr.Value()
	}
	a, ok := container.(*objects.Array)
	if !ok {
		op.vm.Shutdown(fmt.Errorf("cannot take the address of an element of a %s", container.TypeName()))
		return
	}
	ptr, err := a.ElementAddress(op.vm.FrameId(), int(index.AsInt64()))
	if err != nil {
		op.vm.Shutdown(err)
		return
	}
	op.vm.StackPush(ptr)
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpElementAddress) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

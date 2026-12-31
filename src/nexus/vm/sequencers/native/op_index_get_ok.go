package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpIndexGetOk)
}

// OpIndexGetOk pops a key and a map and pushes the element (the zero value
// when missing) and whether the key is present: v, ok := m[k].
type OpIndexGetOk struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpIndexGetOk creates the executor of the OpIndexGetOk opcode.
func NewOpIndexGetOk() handler.IOpExecutor {
	return &OpIndexGetOk{
		opcode: opcodes.NewOpcode(OpIndexGetOkId, _noOperands, "OpIndexGetOk"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpIndexGetOk) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpIndexGetOk) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpIndexGetOk) Execute(_ *handler.Decoder) {
	key := op.vm.StackPop()
	container := op.vm.StackPop()
	if ptr, ok := container.(*objects.ObjectPointer); ok {
		container = *ptr.Value()
	}
	m, ok := container.(*objects.Map)
	if !ok {
		if container.Nil() { // a nil map: no element
			op.vm.StackPush(op.vm.Factory().UndefinedValue())
			op.vm.StackPush(op.vm.Factory().FalseValue())
			return
		}
		op.vm.Shutdown(fmt.Errorf("comma-ok index of a %s (map expected)", container.TypeName()))
		return
	}
	v, present := m.Lookup(op.vm.FrameId(), key)
	op.vm.StackPush(v)
	if present {
		op.vm.StackPush(op.vm.Factory().TrueValue())
	} else {
		op.vm.StackPush(op.vm.Factory().FalseValue())
	}
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpIndexGetOk) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

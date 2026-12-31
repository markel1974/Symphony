package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpLocalBoxDefine)
}

// OpLocalBoxDefine: OpLocalBoxDefine defines a boxed local: a new cell holding the value on top of the stack is stored in the slot; the value stays on the stack.
type OpLocalBoxDefine struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpLocalBoxDefine creates the executor of the OpLocalBoxDefine opcode (operand: local index).
func NewOpLocalBoxDefine() handler.IOpExecutor {
	operands := []opcodes.OperandFeature{opcodes.SzUint16}
	return &OpLocalBoxDefine{
		opcode: opcodes.NewOpcode(OpLocalBoxDefineId, operands, "OpLocalBoxDefine"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpLocalBoxDefine) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpLocalBoxDefine) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpLocalBoxDefine) Execute(decoder *handler.Decoder) {
	localIndex := decoder.Operand(0)
	val := op.vm.StackPeek()
	v := val
	cell := op.vm.Factory().NewObjectPointer(op.vm.FrameId(), &v)
	op.vm.StackSetBP(uint(localIndex), cell)
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpLocalBoxDefine) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

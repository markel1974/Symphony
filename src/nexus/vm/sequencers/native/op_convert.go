package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
)

func init() {
	SequencerRegister(NewOpConvert)
}

// OpConvert pops a number and pushes it converted to a numeric type (its
// operand: an objects.IntKind, objects.ConvertFloat64 or ConvertFloat32), T(x).
type OpConvert struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpConvert creates the executor of the OpConvert opcode.
func NewOpConvert() handler.IOpExecutor {
	return &OpConvert{
		opcode: opcodes.NewOpcode(OpConvertId, []opcodes.OperandFeature{opcodes.SzUint8}, "OpConvert"),
		vm:     nil,
	}
}

// Opcode returns the opcode associated with the instance.
func (op *OpConvert) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind verifies the VM grants full access and stores it.
func (op *OpConvert) Bind(vm handler.IVM) error {
	vmT, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("vm does not implement IVMFullAccess")
	}
	op.vm = vmT
	return nil
}

// Execute runs the opcode.
func (op *OpConvert) Execute(decoder *handler.Decoder) {
	target := uint8(decoder.Operand(0))
	res, err := objects.ConvertNumeric(op.vm.Factory(), op.vm.FrameId(), op.vm.StackPop(), target)
	if err != nil {
		op.vm.Shutdown(err)
		return
	}
	op.vm.StackPush(res)
}

// Compile returns ErrUnimplemented (no native compilation).
func (op *OpConvert) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

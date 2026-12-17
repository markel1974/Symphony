package native

import (
	"fmt"

	"github.com/markel1974/symphony/src/vm/handler"
	"github.com/markel1974/symphony/src/vm/objects"
	"github.com/markel1974/symphony/src/vm/opcodes"
)

// init initializes the package by registering the NewOpSelect operation using SequencerRegister.
func init() {
	SequencerRegister(NewOpSelect)
}

// OpSelect represents an operation for selecting among multiple channel operations in a virtual machine context.
type OpSelect struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpSelect creates a new instance of OpSelect and returns it as an IOpExecutor implementation.
func NewOpSelect() handler.IOpExecutor {
	return &OpSelect{
		opcode: opcodes.NewOpcode(OpSelectId, []opcodes.OperandFeature{opcodes.SzUint16}, "OpSelect"),
		vm:     nil,
	}
}

// Opcode returns the Opcode instance associated with the current OpSelect operation.
func (op *OpSelect) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind associates the provided IVM instance with the OpSelect instance.
func (op *OpSelect) Bind(vm handler.IVM) error {
	fullAccess, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("OpSelect requires IVMFullAccess")
	}
	op.vm = fullAccess
	return nil
}

// Compile implements the IJitExecutor interface, returning an ErrUnimplemented as this operation is not yet JIT compiled.
func (op *OpSelect) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

// Execute processes the OpSelect operation within the virtual machine context.
func (op *OpSelect) Execute(decoder *handler.Decoder) {
	tableIdx := decoder.Operand(0)
	tableObj, err := op.vm.ConstantsGet(uint(tableIdx))
	if err != nil {
		op.vm.Shutdown(fmt.Errorf("select table constant error: %w", err))
		return
	}
	table, ok := tableObj.(*objects.SelectTable)
	if !ok {
		op.vm.Shutdown(fmt.Errorf("select table: expected *objects.SelectTable, got %T", tableObj))
		return
	}

	data := table.AsBytes()
	if len(data) < 4 {
		op.vm.Shutdown(fmt.Errorf("select table: data too short (%d bytes)", len(data)))
		return
	}

	// Header: caseCount (uint32)
	caseCount := uint32(data[0]) | uint32(data[1])<<8 | uint32(data[2])<<16 | uint32(data[3])<<24
	offset := uint32(4)

	var readyCase int = -1
	var readyIsSend bool
	var bodyIp uint

	for i := uint32(0); i < caseCount; i++ {
		if offset+9 > uint32(len(data)) {
			op.vm.Shutdown(fmt.Errorf("select table: insufficient data for case %d", i))
			return
		}

		isSend := data[offset] != 0
		isDefault := data[offset+1] != 0
		chIdx := uint32(data[offset+2]) | uint32(data[offset+3])<<8 | uint32(data[offset+4])<<16
		bodyIp = uint(uint32(data[offset+5]) | uint32(data[offset+6])<<8 | uint32(data[offset+7])<<16 | uint32(data[offset+8])<<24)
		offset += 9

		if isDefault {
			readyCase = int(i)
			readyIsSend = isSend
			break
		}

		chObj, err := op.vm.ConstantsGet(uint(chIdx))
		if err != nil {
			op.vm.Shutdown(fmt.Errorf("select case %d: constant error: %w", i, err))
			return
		}
		ch, ok := chObj.(*objects.Chan)
		if !ok {
			op.vm.Shutdown(fmt.Errorf("select case %d: expected *objects.Chan, got %T", i, chObj))
			return
		}

		chData := ch.Data()
		if isSend {
			// Send is ready if there's a receiver waiting or buffer has space
			if chData.SendQueueLen() > 0 || chData.BufferLen() < chData.Capacity() {
				readyCase = int(i)
				readyIsSend = true
				break
			}
		} else {
			// Recv is ready if buffer has value or sender waiting
			if chData.BufferLen() > 0 || chData.SendQueueLen() > 0 {
				readyCase = int(i)
				readyIsSend = false
				break
			}
		}
	}

	if readyCase == -1 {
		// No case ready; block the core and register on all channels
		offset = 4 // reset
		for i := uint32(0); i < caseCount; i++ {
			if offset+9 > uint32(len(data)) {
				op.vm.Shutdown(fmt.Errorf("select table: insufficient data for case %d", i))
				return
			}
			isSend := data[offset] != 0
			isDefault := data[offset+1] != 0
			chIdx := uint32(data[offset+2]) | uint32(data[offset+3])<<8 | uint32(data[offset+4])<<16
			offset += 9

			if isDefault {
				continue // default case doesn't register
			}

			chObj, err := op.vm.ConstantsGet(uint(chIdx))
			if err != nil {
				op.vm.Shutdown(fmt.Errorf("select case %d: constant error: %w", i, err))
				return
			}
			ch, ok := chObj.(*objects.Chan)
			if !ok {
				op.vm.Shutdown(fmt.Errorf("select case %d: expected *objects.Chan, got %T", i, chObj))
				return
			}

			if isSend {
				ch.Data().AddSend(op.vm.CoreId())
			} else {
				ch.Data().AddRecv(op.vm.CoreId())
			}
		}

		op.vm.SetIp(op.vm.GetIpStart())
		op.vm.BlockCurrentCore()
		return
	}

	// A case is ready: jump to its body IP.
	// For receive cases, we need to push the received value onto the stack.
	// The compiler will emit the value push after OpSelect if needed.
	if !readyIsSend {
		// Check if this is the default case
		offset = 4 + uint32(readyCase)*9
		isDefault := data[offset+1] != 0
		if isDefault {
			// Default case: no channel operation, just jump to body
			op.vm.SetIp(bodyIp)
			return
		}

		// Find the channel for the ready case
		chIdxOffset := 4 + uint32(readyCase)*9 + 2
		if chIdxOffset+2 > uint32(len(data)) {
			op.vm.Shutdown(fmt.Errorf("select: malformed table at case %d", readyCase))
			return
		}
		chIdx := uint32(data[chIdxOffset]) | uint32(data[chIdxOffset+1])<<8 | uint32(data[chIdxOffset+2])<<16
		chObj, err := op.vm.ConstantsGet(uint(chIdx))
		if err != nil {
			op.vm.Shutdown(fmt.Errorf("select: constant error for channel: %w", err))
			return
		}
		ch, ok := chObj.(*objects.Chan)
		if !ok {
			op.vm.Shutdown(fmt.Errorf("select: expected *objects.Chan, got %T", chObj))
			return
		}
		// Receive the value
		val := ch.Data().GetBuffer()
		if val != nil {
			op.vm.StackPush(val)
		} else {
			// If buffer is empty but sender was waiting, we should have woken them
			// This case shouldn't happen in normal flow
			op.vm.StackPush(ch.ZeroValue(op.vm.FrameId()))
		}
		// Wake any blocked sender
		if wakeId, wakeOk := ch.Data().GetSend(); wakeOk {
			op.vm.WakeCore(wakeId)
		}
	}

	op.vm.SetIp(bodyIp)
}

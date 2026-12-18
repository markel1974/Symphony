package native

import (
	"encoding/binary"
	"fmt"

	"github.com/markel1974/symphony/src/vm/handler"
	"github.com/markel1974/symphony/src/vm/objects"
	"github.com/markel1974/symphony/src/vm/opcodes"
)

// init registers the OpSelect operation executor to the sequencer using SequencerRegister.
func init() {
	SequencerRegister(NewOpSelect)
}

// OpSelect is the runtime executor for a Go-style select statement. It is a pure
// dispatcher: it never performs channel operations itself. Instead it scans the
// readiness of every case's channel and jumps to the selected case's body, which
// contains the full send/receive sequence emitted by the compiler.
//
// It carries a single operand: the index (into the constant pool) of a
// *objects.SelectTable describing the cases. The table layout is defined by
// the objects.SelectTable* constants (header + one fixed-size entry per case).
type OpSelect struct {
	opcode *opcodes.Opcode
	vm     handler.IVMFullAccess
}

// NewOpSelect creates a new instance of OpSelect and returns it as an IOpExecutor implementation.
func NewOpSelect() handler.IOpExecutor {
	operands := []opcodes.OperandFeature{opcodes.SzUint16}
	return &OpSelect{
		opcode: opcodes.NewOpcode(OpSelectId, operands, "OpSelect"),
		vm:     nil,
	}
}

// Opcode returns the Opcode instance associated with the current OpSelect operation.
func (op *OpSelect) Opcode() *opcodes.Opcode {
	return op.opcode
}

// Bind associates the provided IVM instance with the OpSelect operation.
func (op *OpSelect) Bind(vm handler.IVM) error {
	access, ok := vm.(handler.IVMFullAccess)
	if !ok {
		return fmt.Errorf("invalid VM type: expected IVMFullAccess, got %T", vm)
	}
	op.vm = access
	return nil
}

// Execute performs the select dispatch. It reads the constant-pool table index from the
// instruction operand, decodes the case table, scans readiness (without consuming any
// channel state), and jumps to the body of the first ready case. If no case is ready and a
// default case exists, the default body is selected. Otherwise the core blocks on all case
// channels and the instruction is retried after being woken.
func (op *OpSelect) Execute(decoder *handler.Decoder) {
	tableIdx := uint(decoder.Operand(0))

	tableObj, err := op.vm.ConstantsGet(tableIdx)
	if err != nil {
		op.vm.Shutdown(fmt.Errorf("select table constant lookup failed: %v", err))
		return
	}
	table, ok := tableObj.(*objects.SelectTable)
	if !ok {
		op.vm.Shutdown(fmt.Errorf("select table constant is not a SelectTable"))
		return
	}

	data := table.AsBytes()
	if len(data) < objects.SelectTableHeaderLen {
		op.vm.Shutdown(fmt.Errorf("malformed select table: too short"))
		return
	}
	caseCount := int(binary.LittleEndian.Uint32(data[0:objects.SelectTableHeaderLen]))
	if len(data) < objects.SelectTableLen(caseCount) {
		op.vm.Shutdown(fmt.Errorf("malformed select table: truncated"))
		return
	}

	// Parse the cases and find the first ready one.
	chosen := -1
	defaultIdx := -1
	for i := 0; i < caseCount; i++ {
		off := objects.SelectTableHeaderLen + i*objects.SelectTableCaseLen
		isSend := data[off+objects.SelectCaseIsSendOffset] != 0
		isDefault := data[off+objects.SelectCaseIsDefaultOffset] != 0
		if isDefault {
			defaultIdx = i
			continue
		}

		localIdx := uint(data[off+objects.SelectCaseLocalIdxOffset]) |
			uint(data[off+objects.SelectCaseLocalIdxOffset+1])<<8 |
			uint(data[off+objects.SelectCaseLocalIdxOffset+2])<<16

		// Resolve the channel from the frame's local slot.
		chObj := op.vm.StackPeekBP(localIdx)
		ch, ok := chObj.(*objects.Chan)
		if !ok || ch == nil {
			// Not a valid channel; treat as not ready.
			continue
		}
		chData := ch.Data()

		if isSend {
			// A send is ready if the buffer has room or a receiver is waiting.
			if chData.BufferLen() < chData.Capacity() || chData.RecvQueueLen() > 0 {
				chosen = i
				break
			}
		} else {
			// A receive is ready if the buffer has a value, a sender is waiting,
			// or the channel is closed (which yields the zero value).
			if chData.BufferLen() > 0 || chData.SendQueueLen() > 0 || ch.IsClosed() {
				chosen = i
				break
			}
		}
	}

	if chosen >= 0 {
		// Jump to the chosen case body. The bodyIp was stored in the loop above.
		off := objects.SelectTableHeaderLen + chosen*objects.SelectTableCaseLen
		bodyIp := binary.LittleEndian.Uint32(data[off+objects.SelectCaseBodyIpOffset : off+objects.SelectCaseBodyIpOffset+4])
		op.vm.SetIp(uint(bodyIp))
		return
	}

	// No case is ready. If a default exists, select it.
	if defaultIdx >= 0 {
		off := objects.SelectTableHeaderLen + defaultIdx*objects.SelectTableCaseLen
		bodyIp := binary.LittleEndian.Uint32(data[off+objects.SelectCaseBodyIpOffset : off+objects.SelectCaseBodyIpOffset+4])
		op.vm.SetIp(uint(bodyIp))
		return
	}

	// Block on all case channels until one becomes ready, then retry.
	for i := 0; i < caseCount; i++ {
		off := objects.SelectTableHeaderLen + i*objects.SelectTableCaseLen
		isSend := data[off+objects.SelectCaseIsSendOffset] != 0
		isDefault := data[off+objects.SelectCaseIsDefaultOffset] != 0
		if isDefault {
			continue
		}
		localIdx := uint(data[off+objects.SelectCaseLocalIdxOffset]) |
			uint(data[off+objects.SelectCaseLocalIdxOffset+1])<<8 |
			uint(data[off+objects.SelectCaseLocalIdxOffset+2])<<16
		chObj := op.vm.StackPeekBP(localIdx)
		ch, ok := chObj.(*objects.Chan)
		if !ok || ch == nil {
			continue
		}
		chData := ch.Data()
		if isSend {
			chData.AddSend(op.vm.CoreId())
		} else {
			chData.AddRecv(op.vm.CoreId())
		}
	}
	op.vm.SetIp(op.vm.GetIpStart())
	op.vm.BlockCurrentCore()
}

// Compile generates bytecode for the operation, returning an error if the functionality is unimplemented.
func (op *OpSelect) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}
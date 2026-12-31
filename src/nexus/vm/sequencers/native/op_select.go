package native

import (
	"encoding/binary"
	"fmt"
	"math/rand/v2"

	"github.com/markel1974/symphony/src/nexus/vm/handler"
	"github.com/markel1974/symphony/src/nexus/vm/objects"
	"github.com/markel1974/symphony/src/nexus/vm/opcodes"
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
// *objects.SelectTable describing the cases. The table layout (header length,
// per-case length, and field offsets) is read at runtime from the bytecode
// metadata section, so it never relies on compile-time constants.
type OpSelect struct {
	opcode      *opcodes.Opcode
	vm          handler.IVMFullAccess
	headerLen   int
	caseLen     int
	isSendOff   int
	isDefOff    int
	localIdxOff int
	bodyIpOff   int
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
	meta := op.vm.SelectMeta()
	if meta == nil {
		return fmt.Errorf("select: bytecode metadata missing")
	}
	op.headerLen = int(meta.SelectHeaderLen)
	op.caseLen = int(meta.SelectCaseLen)
	op.isSendOff = int(meta.SelectIsSendOff)
	op.isDefOff = int(meta.SelectIsDefOff)
	op.localIdxOff = int(meta.SelectLocalIdxOff)
	op.bodyIpOff = int(meta.SelectBodyIpOff)
	return nil
}

// Execute performs the select dispatch. It reads the constant-pool table index from the
// instruction operand, decodes the case table using the layout carried by the bytecode
// metadata, scans readiness (without consuming any channel state), and jumps to the body
// of the first ready case. If no case is ready and a default case exists, the default
// body is selected. Otherwise the core blocks on all case channels and the instruction
// is retried after being woken.
func (op *OpSelect) Execute(decoder *handler.Decoder) {
	tableIdx := uint(decoder.Operand(0))

	tableObj, err := op.vm.ConstantsGet(tableIdx)
	if err != nil {
		op.vm.Shutdown(fmt.Errorf("select table constant lookup failed: %v", err))
		return
	}
	table, tOk := tableObj.(*objects.SelectTable)
	if !tOk {
		op.vm.Shutdown(fmt.Errorf("select table constant is not a SelectTable"))
		return
	}

	data := table.AsBytes()
	if len(data) < op.headerLen {
		op.vm.Shutdown(fmt.Errorf("malformed select table: too short"))
		return
	}
	caseCount := int(binary.LittleEndian.Uint32(data[0:op.headerLen]))
	if caseCount < 0 || len(data) < op.headerLen+caseCount*op.caseLen {
		op.vm.Shutdown(fmt.Errorf("malformed select table: truncated"))
		return
	}
	if op.headerLen+op.caseLen < op.isSendOff+1 || op.headerLen+op.caseLen < op.isDefOff+1 ||
		op.headerLen+op.caseLen < op.localIdxOff+3 || op.headerLen+op.caseLen < op.bodyIpOff+4 {
		op.vm.Shutdown(fmt.Errorf("malformed select metadata: case layout out of range"))
		return
	}

	caseOffset := func(i int) int { return op.headerLen + i*op.caseLen }
	caseBodyIp := func(off int) uint {
		return uint(binary.LittleEndian.Uint32(data[off+op.bodyIpOff : off+op.bodyIpOff+4]))
	}
	caseLocalIdx := func(off int) uint {
		return uint(data[off+op.localIdxOff]) |
			uint(data[off+op.localIdxOff+1])<<8 |
			uint(data[off+op.localIdxOff+2])<<16
	}

	// Parse the cases and collect all ready ones. When multiple cases are
	// simultaneously ready, choose uniformly at random (mirroring Go's select
	// fairness to prevent starvation), unless an unbuffered sender has already
	// committed a rendezvous handoff specifically for this woken core.
	var ready []int
	rendezvousIdx := -1
	defaultIdx := -1
	for i := 0; i < caseCount; i++ {
		off := caseOffset(i)
		isSend := data[off+op.isSendOff] != 0
		isDefault := data[off+op.isDefOff] != 0
		if isDefault {
			defaultIdx = i
			continue
		}

		// Resolve the channel from the frame's local slot.
		chObj := localValue(op.vm.StackPeekBP(caseLocalIdx(off)))
		ch, chOk := chObj.(*objects.Chan)
		if !chOk || ch == nil {
			// Not a valid channel; treat as not ready.
			continue
		}
		chData := ch.Data()

		if isSend {
			// send is ready if the buffer has room, a receiver is waiting, or the
			// channel is closed (so OpChanSend executes and panics per Go semantics).
			if chData.BufferLen() < chData.Capacity() || chData.RecvQueueLen() > 0 || ch.IsClosed() {
				ready = append(ready, i)
			}
		} else {
			if chData.BufferLen() > chData.Capacity() && rendezvousIdx < 0 {
				rendezvousIdx = i
			}
			// receive is ready if the buffer has a value, a sender is waiting,
			// or the channel is closed (which yields the zero value).
			if chData.BufferLen() > 0 || chData.SendQueueLen() > 0 || ch.IsClosed() {
				ready = append(ready, i)
			}
		}
	}

	chosen := -1
	if rendezvousIdx >= 0 {
		chosen = rendezvousIdx
	} else if len(ready) == 1 {
		chosen = ready[0]
	} else if len(ready) > 1 {
		chosen = ready[rand.IntN(len(ready))]
	}

	if chosen >= 0 {
		// Jump to the chosen case body.
		op.vm.SetIp(caseBodyIp(caseOffset(chosen)))
		return
	}

	// No case is ready. If a default exists, select it.
	if defaultIdx >= 0 {
		op.vm.SetIp(caseBodyIp(caseOffset(defaultIdx)))
		return
	}

	// Block on all case channels until one becomes ready, then retry.
	// Track each channel on the core so all sibling wait-queue registrations
	// are removed synchronously the moment this core is woken.
	coreId := op.vm.CoreId()
	for i := 0; i < caseCount; i++ {
		off := caseOffset(i)
		isSend := data[off+op.isSendOff] != 0
		isDefault := data[off+op.isDefOff] != 0
		if isDefault {
			continue
		}
		chObj := localValue(op.vm.StackPeekBP(caseLocalIdx(off)))
		ch, chOk := chObj.(*objects.Chan)
		if !chOk || ch == nil {
			continue
		}
		chData := ch.Data()
		if isSend {
			chData.AddSend(coreId)
		} else {
			chData.AddRecv(coreId)
		}
		op.vm.TrackWaitChan(chData)
	}
	op.vm.SetIp(op.vm.GetIpStart())
	op.vm.BlockCurrentCore()
}

// Compile generates bytecode for the operation, returning an error if the functionality is unimplemented.
func (op *OpSelect) Compile() ([]byte, error) {
	return nil, objects.ErrUnimplemented
}

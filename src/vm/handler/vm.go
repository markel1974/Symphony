package handler

import (
	"fmt"
	"io"
	"time"

	"github.com/markel1974/symphony/src/vm/bytecode"
	"github.com/markel1974/symphony/src/vm/objects"
	"github.com/markel1974/symphony/src/vm/objects/contracts"
	"github.com/markel1974/symphony/src/vm/opcodes"
)

const version = "0.1"

// stackSize specifies the size limit of the stack for function execution.
// maxFrames indicates the maximum number of call frames allowed.
const (
	stackSize       = 1024
	maxFrames       = 512
	maxCores        = 8
	maxElasticCores = 4096
)

// pendingAction represents an asynchronous goroutine invocation queued when all VM cores are saturated.
type pendingAction struct {
	callee *objects.Func
	args   []objects.IObject
}

type Error struct {
	error
	id uint
}

func NewError(err error, id uint) *Error {
	return &Error{
		error: err,
		id:    id,
	}
}

type VM struct {
	gk                 objects.IGateKeeper
	seq                ISequencer
	op                 opcodes.IOpcodes
	bc                 *bytecode.Bytecode
	meta               *objects.BytecodeMeta
	imports            *Imports
	constants          *Constants
	globals            *Globals
	retValues          bool
	error              *Error
	shutdown           bool
	coreMainId         int
	cores              []*Core
	coresRunning       []*Core
	coresFree          []*Core
	coresBlocked       []*Core
	pendingActions     []pendingAction
	peakPendingActions int
	counterIterations  uint64
	counterStart       uint64
	maxCores           int
	maxFrames          int
	stackSize          int
	// sequencerFactory resolves the sequencer implementation for a sequencer
	// id recorded in the bytecode metadata. It is optional: when nil, the VM
	// only verifies that the bytecode targets a known sequencer id.
	sequencerFactory func(id string) (ISequencer, error)
}

func NewVM(gk objects.IGateKeeper, seq ISequencer, op opcodes.IOpcodes, sequencerFactory ...func(id string) (ISequencer, error)) *VM {
	v := &VM{
		seq:       seq,
		gk:        gk,
		op:        op,
		error:     nil,
		retValues: false,
		maxCores:  maxCores,
		maxFrames: maxFrames,
		stackSize: stackSize,
	}
	if len(sequencerFactory) > 0 {
		v.sequencerFactory = sequencerFactory[0]
	}
	v.imports = NewImports(gk)
	v.constants = NewConstants(gk)
	v.globals = NewGlobals(gk)
	return v
}

// SetMaxCores sets the maximum number of cores that the virtual machine can utilize.
func (v *VM) SetMaxCores(c int) {
	v.maxCores = c
}

// SetMaxFrames sets the maximum number of stack frames allowed in the virtual machine.
func (v *VM) SetMaxFrames(f int) {
	v.maxFrames = f
}

// SetStackSize sets the maximum size of the stack for the virtual machine.
func (v *VM) SetStackSize(s int) {
	v.stackSize = s
}

// Version returns the version of the virtual machine.
func (v *VM) Version() string {
	return version
}

// AllocatedCores returns the total number of Core instances currently allocated in the VM pool.
func (v *VM) AllocatedCores() int {
	return len(v.cores)
}

// PendingActions returns the current number of queued goroutine actions waiting for a free core.
func (v *VM) PendingActions() int {
	return len(v.pendingActions)
}

// PeakPendingActions returns the high-water mark of queued goroutine actions observed during the last execution.
func (v *VM) PeakPendingActions() int {
	return v.peakPendingActions
}

// Setup initializes the virtual machine with the provided bytecode and loader components.
func (v *VM) Setup(loader bytecode.ILoader, codes ...*bytecode.Bytecode) (map[string]uint, error) {
	//var test IVMFullAccess = v.core
	//fmt.Println("Core.Setup", test)
	var err error
	switch len(codes) {
	case 1:
		v.bc = codes[0]
	default:
		relocator := bytecode.NewRelocator(v.gk, loader, v.op, bytecode.PreInitFunction, bytecode.InitFunction)
		for _, code := range codes {
			relocator.Add(code)
		}
		if v.bc, err = relocator.Relocate(); err != nil {
			return nil, err
		}
	}
	if v.bc == nil {
		return nil, fmt.Errorf("no bytecode provided")
	}
	// Validate the metadata section: it must contain exactly one BytecodeMeta
	// whose format version matches this VM. No fallback to compile-time
	// constants is performed.
	meta := v.bc.Metadata()
	if len(meta) != 1 {
		return nil, fmt.Errorf("bytecode metadata: expected exactly 1 metadata object, got %d", len(meta))
	}
	bm, ok := meta[0].(*objects.BytecodeMeta)
	if !ok {
		return nil, fmt.Errorf("bytecode metadata: expected *objects.BytecodeMeta, got %T", meta[0])
	}
	if bm.Version != contracts.FormatVersion {
		return nil, fmt.Errorf("unsupported bytecode format version: bytecode is v%d, VM supports v%d", bm.Version, contracts.FormatVersion)
	}
	// Validate the sequencer the bytecode targets: the VM must run the
	// bytecode on the sequencer it was compiled for. When no factory is
	// injected, only known ids are accepted (the VM keeps its own sequencer).
	//switch bm.SequencerId {
	////case contracts.SequencerNative:
	//default:
	//	return nil, fmt.Errorf("unsupported sequencer id: bytecode targets '%s'", bm.SequencerId)
	//}
	if v.sequencerFactory != nil {
		seq, err := v.sequencerFactory(bm.SequencerId)
		if err != nil {
			return nil, err
		}
		if err = seq.Setup(); err != nil {
			return nil, err
		}
		v.seq = seq
	}
	if err = v.imports.Setup(loader, v.bc.Imports()); err != nil {
		return nil, err
	}
	if err = v.globals.Setup(v.bc.Globals()); err != nil {
		return nil, err
	}
	entryPoints, err := v.constants.Setup(v.bc.Constants(), bytecode.PreInitFunction, bytecode.InitFunction)
	if err != nil {
		return nil, err
	}
	v.meta = bm
	v.cores = make([]*Core, 0, 1)
	if _, err = v.allocateCore(); err != nil {
		return nil, err
	}
	for _, preInit := range v.constants.PreInitFuncs() {
		if _, err = v.exec(preInit, false); err != nil {
			return nil, err
		}
	}
	for _, init := range v.constants.InitFuncs() {
		if _, err = v.exec(init, false); err != nil {
			return nil, err
		}
	}
	return entryPoints, nil
}

// Statistics returns three uint64 values: start, allocated objects, and a counter from the Core instance.
func (v *VM) Statistics() (uint64, uint64, uint64, uint64) {
	framesMax := uint64(0)
	for _, c := range v.cores {
		framesMax += c.FramesMax()
	}
	return v.counterStart, v.gk.AllocatedObjects(), v.counterIterations, framesMax
}

// EnableRetValues sets the flag to enable or disable returning multiple values from the virtual machine's execution.
func (v *VM) EnableRetValues(retValues bool) {
	v.retValues = retValues
}

// Print prints the current state of the virtual machine's stack to the console.'
func (v *VM) Print(writer io.Writer) {
	for _, core := range v.cores {
		core.Print(writer)
	}
}

// GetReturnValue returns the value from the top of the stack as an interface value.
func (v *VM) GetReturnValue(idx int) interface{} {
	if v.coreMainId < 0 || v.coreMainId >= len(v.cores) {
		return nil
	}
	return v.cores[v.coreMainId].GetReturnValue(idx)
}

// GetReturnValues returns the values from the top of the stack as an array of interface values.
func (v *VM) GetReturnValues() []interface{} {
	if v.coreMainId < 0 || v.coreMainId >= len(v.cores) {
		return nil
	}
	return v.cores[v.coreMainId].GetReturnValues()
}

// Run executes the main function identified by mainId with the provided arguments in the virtual machine context.
func (v *VM) Run(mainId uint, args ...interface{}) ([]interface{}, error) {
	entryFn, err := v.constants.RetrieveFunc(mainId)
	if err != nil {
		return nil, err
	}
	return v.exec(entryFn, v.retValues, args...)
}

// Run executes the virtual machine's bytecode, managing the stack, frames, and instruction pointer state.
func (v *VM) exec(mainFn *objects.Func, ret bool, args ...interface{}) ([]interface{}, error) {
	v.shutdown = false
	v.error = nil
	v.counterIterations = 0
	v.counterStart = uint64(time.Now().UnixMilli())

	v.gk.Reset()

	v.coreMainId = -1
	v.pendingActions = v.pendingActions[:0]
	v.peakPendingActions = 0
	v.coresRunning = make([]*Core, 0, len(v.cores))
	v.coresFree = make([]*Core, len(v.cores))
	v.coresBlocked = make([]*Core, 0, len(v.cores))
	for idx, core := range v.cores {
		core.Reset()
		v.coresFree[idx] = core
	}

	v.coreCreate(0, mainFn, v.gk.FromArrayInterfaces(objects.FrameStatic, args))

	for !v.shutdown {
		if len(v.coresRunning) == 0 {
			// If all currently allocated cores are blocked while pending actions
			// remain in the queue (e.g. a queued producer needed to unblock them),
			// dispatch one queued action onto a free or elastic core to make progress.
			if len(v.pendingActions) > 0 {
				if v.dispatchPendingAction(true) {
					continue
				}
			}
			v.shutdown = true
			v.error = NewError(fmt.Errorf("all goroutines are asleep - deadlock"), 0)
			break
		}
		for i := len(v.coresRunning) - 1; i >= 0; i-- {
			if v.shutdown {
				break
			}
			if i >= len(v.coresRunning) {
				continue
			}
			core := v.coresRunning[i]
			if core.runningIndex < 0 {
				continue
			}
			v.counterIterations++
			core.Execute()
		}
	}

	for _, core := range v.coresRunning {
		core.Finalize()
	}
	for _, core := range v.coresBlocked {
		core.Finalize()
	}

	if v.error != nil {
		return nil, v.error
	}

	if ret {
		return v.GetReturnValues(), nil
	}

	return nil, nil
}

// allocateCore instantiates and configures a new Core on demand up to v.maxCores.
func (v *VM) allocateCore() (*Core, error) {
	return v.allocateCoreWithLimit(v.maxCores)
}

// allocateCoreWithLimit instantiates and configures a new Core on demand up to limit.
func (v *VM) allocateCoreWithLimit(limit int) (*Core, error) {
	if limit <= 0 || len(v.cores) >= limit {
		return nil, fmt.Errorf("no cores available (max %d reached)", limit)
	}
	id := uint(len(v.cores))
	core := NewCore(v.gk, v.maxFrames, v.stackSize, id, v.coreShutdown, v.coreCreate, v.coreBlock, v.coreWake)
	if err := core.Setup(v.imports, v.constants, v.globals, v.meta, v.seq); err != nil {
		return nil, err
	}
	v.cores = append(v.cores, core)
	return core, nil
}

// startCore binds a Core to callee/args and places it into coresRunning.
func (v *VM) startCore(core *Core, callee *objects.Func, args []objects.IObject) {
	if v.coreMainId < 0 {
		v.coreMainId = int(core.Id())
	}
	runningIndex := len(v.coresRunning)
	v.coresRunning = append(v.coresRunning, core)
	if err := core.Initialize(runningIndex, callee, args); err != nil {
		v.coreShutdown(core.Id(), err)
	}
}

// enqueuePendingAction appends an asynchronous task to the FIFO saturation queue.
func (v *VM) enqueuePendingAction(callee *objects.Func, args []objects.IObject) {
	argsCopy := make([]objects.IObject, len(args))
	copy(argsCopy, args)
	v.pendingActions = append(v.pendingActions, pendingAction{
		callee: callee,
		args:   argsCopy,
	})
	if len(v.pendingActions) > v.peakPendingActions {
		v.peakPendingActions = len(v.pendingActions)
	}
}

// dispatchPendingAction pops the oldest queued action and runs it on a free core
// (or an elastic core when allowElastic is true and all allocated cores are blocked).
func (v *VM) dispatchPendingAction(allowElastic bool) bool {
	if len(v.pendingActions) == 0 {
		return false
	}
	var core *Core
	if len(v.coresFree) > 0 {
		freeIdx := len(v.coresFree) - 1
		core = v.coresFree[freeIdx]
		v.coresFree = v.coresFree[:freeIdx]
	} else if len(v.cores) < v.maxCores {
		var err error
		core, err = v.allocateCore()
		if err != nil {
			v.shutdown = true
			v.error = NewError(err, 0)
			return false
		}
	} else if allowElastic {
		elasticLimit := maxElasticCores
		if v.maxCores > elasticLimit {
			elasticLimit = v.maxCores
		}
		var err error
		core, err = v.allocateCoreWithLimit(elasticLimit)
		if err != nil {
			v.shutdown = true
			v.error = NewError(err, 0)
			return false
		}
	} else {
		return false
	}

	action := v.pendingActions[0]
	v.pendingActions[0] = pendingAction{}
	v.pendingActions = v.pendingActions[1:]
	if len(v.pendingActions) == 0 {
		v.pendingActions = v.pendingActions[:0]
	}

	v.startCore(core, action.callee, action.args)
	return true
}

// coreCreate acquires a free core from the pool (or lazily allocates a new one up to maxCores).
// When all maxCores are saturated, the action is queued in pendingActions and dispatched FIFO
// as soon as an active core finishes.
func (v *VM) coreCreate(_ uint, callee *objects.Func, args []objects.IObject) {
	if v.coreMainId >= 0 && len(v.coresRunning) >= v.maxCores {
		v.enqueuePendingAction(callee, args)
		return
	}
	if len(v.coresFree) > 0 {
		freeIdx := len(v.coresFree) - 1
		core := v.coresFree[freeIdx]
		v.coresFree = v.coresFree[:freeIdx]
		v.startCore(core, callee, args)
		return
	}
	if len(v.cores) < v.maxCores {
		core, err := v.allocateCore()
		if err != nil {
			v.shutdown = true
			v.error = NewError(err, 0)
			return
		}
		v.startCore(core, callee, args)
		return
	}
	// All maxCores are currently occupied (running or blocked): queue for later execution.
	v.enqueuePendingAction(callee, args)
}

// coreShutdown handles shutting down a core by finalizing its state, removing it from the running list, and marking it as free.
// If an error is provided, the VM is set to shutdown mode with the error stored for diagnostics.
// If the ID is 0, the VM is also shut down to prevent invalid operations.
// The method ensures proper reallocation of resources while maintaining consistency in the running cores list.
func (v *VM) coreShutdown(id uint, err error) {
	core := v.cores[id]
	if err != nil {
		filePos, _ := v.bc.Position(core.SourcePos())
		err = fmt.Errorf("%w at %s", err, filePos)
		for _, frame := range core.FramesUnroll() {
			filePos, _ = v.bc.Position(frame.SourcePos(int(frame.SavedIP()) - 1))
			err = fmt.Errorf("%w at %s", err, filePos)
		}
		v.shutdown = true
		v.error = NewError(err, id)
		return
	}
	if int(id) == v.coreMainId {
		v.shutdown = true
		return
	}

	runningIndex := core.Finalize()
	if runningIndex < 0 {
		return
	}
	lastIndex := len(v.coresRunning) - 1
	lastCore := v.coresRunning[lastIndex]
	v.coresRunning[runningIndex] = lastCore

	lastCore.Update(runningIndex)
	v.coresRunning = v.coresRunning[:lastIndex]

	v.coresFree = append(v.coresFree, core)

	if !v.shutdown && len(v.pendingActions) > 0 && len(v.coresRunning) < v.maxCores {
		v.dispatchPendingAction(false)
	}
}

// coreBlock moves a core from the running queue to the blocked queue.
func (v *VM) coreBlock(id uint) {
	core := v.cores[id]
	runningIndex := core.runningIndex
	if runningIndex < 0 {
		return
	}

	lastIndex := len(v.coresRunning) - 1
	lastCore := v.coresRunning[lastIndex]
	v.coresRunning[runningIndex] = lastCore
	lastCore.Update(runningIndex)
	v.coresRunning = v.coresRunning[:lastIndex]

	core.Update(-1)
	v.coresBlocked = append(v.coresBlocked, core)
}

// coreWake moves a core from the blocked queue to the running queue.
// It returns true if the core was blocked and transitioned to running, or false if it was not blocked.
func (v *VM) coreWake(id uint) bool {
	core := v.cores[id]
	blockedIdx := -1
	for i, c := range v.coresBlocked {
		if c.id == id {
			blockedIdx = i
			break
		}
	}
	if blockedIdx < 0 {
		return false // not in blocked queue
	}

	lastIndex := len(v.coresBlocked) - 1
	lastCore := v.coresBlocked[lastIndex]
	v.coresBlocked[blockedIdx] = lastCore
	v.coresBlocked = v.coresBlocked[:lastIndex]

	core.ClearWaitChans()

	runningIndex := len(v.coresRunning)
	v.coresRunning = append(v.coresRunning, core)
	core.Update(runningIndex)
	return true
}

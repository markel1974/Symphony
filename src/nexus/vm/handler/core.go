package handler

import (
	"errors"
	"fmt"
	"io"

	"github.com/markel1974/symphony/src/nexus/vm/objects"
)

// resetIp is the instruction pointer value used to reset the Core's instruction pointer to the beginning of the main function.'
const (
	resetIp = 0 //
)

// Core represents a virtual machine that executes bytecode instructions, handles stack, and manages execution frames.
type Core struct {
	gk               objects.IGateKeeper
	id               uint
	shutdownSignal   func(id uint, err error)
	createCoreSignal func(id uint, callee *objects.Func, args []objects.IObject)
	blockSignal      func(id uint)
	wakeSignal       func(id uint) bool
	stack            *Stack
	frames           *Frames
	currFrame        *Frame
	ip               uint
	ipStart          uint
	sequencer        []*Decoder
	sequencerMask    int
	imports          *Imports
	constants        *Constants
	globals          *Globals
	selectMeta       *objects.BytecodeMeta
	runningIndex     int
	waitChans        []*objects.ChanData
}

// NewCore initializes and returns a new virtual machine instance configured with the provided components and settings.
func NewCore(gk objects.IGateKeeper, maxFrames int, stackSize int, id uint, shutdownSignal func(id uint, err error), createCoreSignal func(id uint, callee *objects.Func, args []objects.IObject), blockSignal func(id uint), wakeSignal func(id uint) bool) *Core {
	v := &Core{
		gk:               gk,
		id:               id,
		shutdownSignal:   shutdownSignal,
		createCoreSignal: createCoreSignal,
		blockSignal:      blockSignal,
		wakeSignal:       wakeSignal,
		ip:               resetIp,
		runningIndex:     -1,
	}
	v.stack = NewStack(gk, stackSize, v.Shutdown)
	startInterval := id * uint(maxFrames)
	v.frames = NewFrames(gk, maxFrames, startInterval, v.Shutdown)
	return v
}

// Version returns the current version number of the Core instance as an integer.
func (v *Core) Version() int {
	return 1
}

// Id returns the unique identifier of the Core instance.
func (v *Core) Id() uint {
	return v.id
}

// CoreId returns the unique identifier of the Core instance (satisfies IVM).
func (v *Core) CoreId() uint {
	return v.id
}

// Setup initializes the virtual machine with the provided bytecode and loader components.
// The selectMeta argument carries the validated bytecode metadata (select table
// layout); it may be nil only for cores that will never execute a select.
func (v *Core) Setup(imports *Imports, constants *Constants, globals *Globals, selectMeta *objects.BytecodeMeta, seq ISequencer) error {
	executors, mask := seq.Executors()
	v.sequencerMask = mask
	v.sequencer = make([]*Decoder, len(executors))
	v.imports = imports
	v.constants = constants
	v.globals = globals
	v.selectMeta = selectMeta

	for i, s := range executors {
		err := s.Bind(v)
		if err != nil {
			return err
		}
		if v.sequencer[i], err = NewDecoder(s); err != nil {
			return err
		}
	}
	return nil
}

// SelectMeta returns the validated bytecode metadata carried by this core.
// It is used by sequencer operations (e.g. OpSelect) to read the select table
// layout configuration at runtime instead of compile-time constants.
func (v *Core) SelectMeta() *objects.BytecodeMeta {
	return v.selectMeta
}

// Shutdown gracefully terminates the execution of the Core, signaling an error if provided.
func (v *Core) Shutdown(err error) {
	v.shutdownSignal(v.id, err)
}

// CreateObjectPointer creates an object pointer within the current frame and returns it, or an undefined value if an error occurs.
func (v *Core) CreateObjectPointer(obj objects.IObject) objects.IObject {
	freeObjPtr, err := v.Factory().CreateObjectPointer(v.currFrame.Id(), obj)
	if err != nil {
		v.Shutdown(err)
		return v.gk.UndefinedValue()
	}
	return freeObjPtr
}

// CreateClosure creates and returns a new closure object from the given function object and its free variables.
func (v *Core) CreateClosure(fn *objects.Func, objRequired []objects.IObject) objects.IObject {
	cl, ok := fn.Copy(v.currFrame.Id(), 0).(*objects.Func)
	if !ok {
		v.Shutdown(fmt.Errorf("not a function: %s", fn.TypeName()))
		return v.gk.UndefinedValue()
	}
	if err := cl.FreeSet(v.currFrame.Id(), objRequired); err != nil {
		v.Shutdown(err)
		return v.gk.UndefinedValue()
	}
	return cl
}

// CreateError generates a new error object using the provided IObject as a source and assigns it to the current frame.
func (v *Core) CreateError(src objects.IObject) objects.IObject {
	errObj := v.Factory().NewError(v.currFrame.Id(), src.AsString())
	return errObj
}

// CreateSlice creates a slice using the provided high, low, and target objects and returns the resulting IObject.
// If an error occurs during slice creation, it sets the error on the Core and returns an undefined value.
func (v *Core) CreateSlice(highIdx int, lowIdx int, maxIdx int, targetObj objects.IObject) objects.IObject {
	ret, err := v.Factory().CreateSlice(v.currFrame.Id(), highIdx, lowIdx, maxIdx, targetObj)
	if err != nil {
		v.Shutdown(err)
		return v.gk.UndefinedValue()
	}
	return ret
}

// StackPeek returns the object currently at the top of the stack without removing it.
func (v *Core) StackPeek() objects.IObject {
	return v.stack.Peek()
}

// StackPop removes and returns the top element from the Core's execution stack. It delegates the operation to the stack's Pop method.
func (v *Core) StackPop() objects.IObject {
	return v.stack.Pop()
}

// StackPush pushes the given IObject value onto the Core's stack.
func (v *Core) StackPush(value objects.IObject) {
	v.stack.Push(value)
}

// StackSet sets a value in the virtual machine's stack to the provided object.
func (v *Core) StackSet(value objects.IObject) {
	v.stack.Set(value)
}

// StackPeekBP retrieves an object from the stack at the given offset relative to the base pointer of the current frame.
func (v *Core) StackPeekBP(offset uint) objects.IObject {
	return v.stack.PeekAbsolute(uint(v.currFrame.BasePointer()) + offset)
}

// StackSetBP sets a value in the stack at the specified offset from the current frame's base pointer.
func (v *Core) StackSetBP(offset uint, value objects.IObject) {
	v.stack.SetAbsolute(uint(v.currFrame.BasePointer())+offset, value)
}

// StackSetSP sets the value of a stack element at the specified offset from the stack pointer (SP).
func (v *Core) StackSetSP(offset uint, value objects.IObject) {
	v.stack.SetOffset(offset, value)
}

// StackPeekSP retrieves the item at the specified offset from the stack, relative to the stack pointer.
func (v *Core) StackPeekSP(offset uint) objects.IObject {
	return v.stack.PeekOffset(offset)
}

// StackPopArray pops a specified number of elements from the stack and returns them as a slice of IObject.
func (v *Core) StackPopArray(numElements uint) objects.IObject {
	a := v.stack.PopArray(numElements)
	arrObj := v.Factory().NewArray(v.currFrame.Id(), a)
	return arrObj
}

// StackPopMap pops a specified number of key-value pairs from the stack and returns them as a map.
func (v *Core) StackPopMap(numElements uint) objects.IObject {
	m := v.stack.PopMap(numElements)
	mObj := v.Factory().NewMap(v.currFrame.Id(), m)
	return mObj
}

// StackPopStruct pops a specified number of key-value pairs from the stack and returns them as a map.
func (v *Core) StackPopStruct(numElements uint) objects.IObject {
	name, s := v.stack.PopStruct(numElements)
	sObj := v.Factory().NewStruct(v.currFrame.Id(), name, s)
	return sObj
}

// StackPopInterface pops `numElements` interfaces from the stack and wraps them into a new `objects.IObject` instance.
func (v *Core) StackPopInterface(numElements int) objects.IObject {
	concrete, iTable := v.stack.PopInterface(numElements)
	iObj := v.Factory().NewInterface(v.currFrame.Id(), concrete, iTable)
	return iObj
}

// StackDecrementCount reduces the count of items on the stack by the specified decrement amount.
func (v *Core) StackDecrementCount(decrement uint) {
	v.stack.DecrementCount(decrement)
}

// StackDecrement decreases the size of the stack by calling the Decrement method on the stack instance.
func (v *Core) StackDecrement() {
	v.stack.Decrement()
}

// ImportsGet fetches an imported object from the current frame using the specified index and returns it as an IObject.
func (v *Core) ImportsGet(idx uint) (objects.IObject, error) {
	return v.imports.Get(v.currFrame.Id(), idx)
}

// ConstantsGet fetches an imported object from the current frame using the specified index and returns it as an IObject.
func (v *Core) ConstantsGet(idx uint) (objects.IObject, error) {
	return v.constants.Get(v.currFrame.Id(), idx)
}

// GlobalsGet retrieves a global object by index from the Core's global container and returns it as an IObject.
func (v *Core) GlobalsGet(idx uint) (objects.IObject, error) {
	return v.globals.Get(idx)
}

// GlobalsSlot returns the storage of a global variable, for its address (&g).
func (v *Core) GlobalsSlot(idx uint) (*objects.IObject, error) {
	return v.globals.Slot(idx)
}

// GlobalsSet assigns an object to the global store at the specified index.
func (v *Core) GlobalsSet(idx uint, obj objects.IObject) error {
	return v.globals.Set(idx, obj)
}

// FrameId returns the identifier of the current frame in the virtual machine.
func (v *Core) FrameId() int {
	return v.currFrame.Id()
}

// FrameDeferredAdd appends the given compiled function to the deferred call stack of the current frame.
func (v *Core) FrameDeferredAdd(obj objects.IObject) {
	v.currFrame.DeferredAdd(obj)
}

// FrameFreeVarsIndex retrieves the object pointer for the specified index from the current frame's free variables.
func (v *Core) FrameFreeVarsIndex(index uint) *objects.ObjectPointer {
	return v.currFrame.FreeVarsIndex(index)
}

// Factory returns the IGateKeeper instance associated with the Core.
func (v *Core) Factory() objects.IGateKeeper {
	return v.gk
}

// SetIp sets the virtual machine's instruction pointer to the specified value.
func (v *Core) SetIp(ip uint) {
	v.ip = ip
}

// GetIp retrieves the current instruction pointer value from the virtual machine.
func (v *Core) GetIp() uint {
	return v.ip
}

// GetIpStart retrieves the start address of the instruction currently being executed.
// This is the address at which the current instruction's header begins, which is needed
// by blocking operations (e.g. channel send/recv) that must rewind the instruction pointer
// to retry the current instruction after being woken up.
func (v *Core) GetIpStart() uint {
	return v.ipStart
}

// Call executes a function or method with the specified number of arguments and handles variadic functions if applicable.
func (v *Core) Call(value objects.IObject, async bool, spread bool, numArgs int) {
	if numArgs < 0 {
		v.Shutdown(fmt.Errorf("invalid number of arguments: %d", numArgs))
		return
	}

	// f(s...) on a variadic function hands s over as the variadic parameter
	// itself (same backing array, as in Go); any other callee gets the elements
	// of s as separate arguments.
	fn, isFunc := value.(*objects.Func)
	passSlice := spread && isFunc && fn.VarArgs()
	if spread && !passSlice {
		var args []objects.IObject
		obj := v.stack.Pop()
		switch z := obj.(type) {
		case *objects.Array:
			z.ForEach(func(i int, v objects.IObject) {
				args = append(args, v)
			})
		default:
			v.Shutdown(fmt.Errorf("unexpected type (array required): %s", obj.TypeName()))
			return
		}
		for _, item := range args {
			v.stack.Push(item)
		}
		numArgs += len(args) - 1
	}

	switch ce := value.(type) {
	case *objects.Func:
		if ce.VarArgs() && !passSlice {
			// the arguments past the fixed ones become the variadic slice
			// (empty when there are none)
			np := ce.NumParameters() - 1
			varArgs := numArgs - np
			if varArgs < 0 {
				v.Shutdown(fmt.Errorf("%s invalid arguments [vargs: true] : want>=%d, got=%d", ce.Name(), np, numArgs))
				return
			}
			elements := v.stack.PopArray(uint(varArgs))
			v.stack.Push(v.gk.NewArray(v.currFrame.Id(), elements))
			numArgs = np + 1
		} else {
			if np := ce.NumParameters(); numArgs != np {
				v.Shutdown(fmt.Errorf("%s invalid arguments [vargs: %v] : want>=%d, got=%d", ce.Name(), ce.VarArgs(), np, numArgs))
				return
			}
		}
		if async {
			args := v.stack.PeekArray(uint(numArgs))
			v.stack.DecrementCount(uint(numArgs) + 1)
			v.createCoreSignal(v.id, ce, args)
		} else {
			v.prepareForCall(ce, numArgs, true)
		}
	default:
		args := v.stack.PeekArray(uint(numArgs))
		v.CallObject(value, numArgs, args...)
	}
}

// CallObject invokes a callable object with the given arguments and handles stack cleanup and error management.
func (v *Core) CallObject(value objects.IObject, numArgs int, args ...objects.IObject) {
	// recover() is a special builtin that must be intercepted at the frame level
	// because it needs access to the panic state maintained during unwinding.
	// The builtin itself cannot reach the *Frame, so we handle it here.
	if fi, ok := value.(*objects.FuncInternal); ok && fi.CallId() == objects.CallIdRecover {
		v.stack.DecrementCount(uint(numArgs) + 1)
		v.handleRecover()
		return
	}
	var closingChan *objects.Chan
	if fi, ok := value.(*objects.FuncInternal); ok && fi.CallId() == objects.CallIdClose && len(args) == 1 {
		closingChan, _ = args[0].(*objects.Chan)
	}
	retCount, ret, err := value.Call(v.currFrame.Id(), args...)
	v.stack.DecrementCount(uint(numArgs) + 1)
	if err != nil {
		// Check if this is a panic (Symphony-level) or a system error
		var panicErr *objects.PanicError
		if errors.As(err, &panicErr) {
			// This is a panic - start unwinding
			v.handlePanic(panicErr.Value)
			return
		}
		// This is a system error - shutdown
		v.Shutdown(objects.ComputeCallError(err, value.TypeName()))
		return
	}
	if closingChan != nil && closingChan.Data() != nil {
		for _, wakeId := range closingChan.Data().DrainWaiters() {
			v.WakeCore(wakeId)
		}
	}
	switch retCount {
	case 0:
		v.stack.Push(v.gk.UndefinedValue())
		return
	case 1:
		if ret != nil {
			v.stack.Push(ret)
		} else {
			v.stack.Push(v.gk.UndefinedValue())
		}
		return
	default:
		container, ok := ret.(*objects.Array)
		if !ok {
			v.Shutdown(fmt.Errorf("invalid return count: %d", retCount))
			return
		}
		container.ForEach(func(x int, obj objects.IObject) {
			v.stack.Push(obj)
		})
		//for _, item := range container.Values() {
		//	v.stack.Push(item)
		//}
		return
	}
}

// Panic is the exported entry point used by sequencer operations (and any other
// component with IVMFullAccess) to raise a Symphony-level panic. It behaves
// exactly like the panic() builtin: it sets the panic value on the current frame
// and begins unwinding so that a deferred recover() can intercept it.
func (v *Core) Panic(value objects.IObject) {
	v.handlePanic(value)
}

// handlePanic initiates panic unwinding by setting the panic value on the current frame
// and starting the unwinding process through deferred calls.
func (v *Core) handlePanic(value objects.IObject) {
	v.unwindPanic(value)
}

// handleRecover implements the recover() builtin. It searches the active frame
// stack (from the current frame upward) for a frame that is unwinding due to a
// panic. When such a frame is found, the panic value is consumed (cleared) and
// returned to the caller, which stops the unwinding process. This mirrors Go's
// semantics where recover() returns the value passed to panic and halts the
// panic propagation for the frame that recovers.
//
// If no frame is panicking, recover() returns the undefined value, matching
// Go's behaviour where recover() returns nil outside of a panicking function.
func (v *Core) handleRecover() {
	// Remember the current frame position so we can restore it after the search.
	// recover() must not permanently alter the frame stack: the deferred closure
	// continues executing in its own frame after the panic value is consumed.
	savedIndex := v.frames.FramesIndex()
	savedFrame := v.currFrame

	// Walk up the frame stack looking for a frame holding an active panic value.
	// The deferred closure that invokes recover() runs in a child frame, while
	// the panic value is stored on the frame that is being unwound (its parent
	// or an ancestor). We scan from the current frame towards the root.
	var recovered objects.IObject
	found := false
	for {
		if panicValue := v.currFrame.GetPanicValue(); panicValue != nil {
			// Found the panicking frame: consume the panic and return its value.
			v.currFrame.ClearPanicValue()
			recovered = panicValue
			found = true
			break
		}
		if !v.frames.CanMovePrevious() {
			break
		}
		v.frames.MovePrevious()
		v.currFrame = v.frames.Previous()
	}

	// Restore the original frame position regardless of the search outcome.
	v.frames.SetFramesIndex(savedIndex)
	v.currFrame = savedFrame

	if found {
		v.stack.Push(recovered)
		return
	}
	// No active panic: recover() yields undefined, as in Go.
	v.stack.Push(v.gk.UndefinedValue())
}

// unwindPanic unwinds the stack looking for frames that can recover from the panic.
// It processes deferred calls and moves up the frame stack until recovery or root frame.
func (v *Core) unwindPanic(value objects.IObject) {
	v.currFrame.SetPanicValue(value)

	// If current frame has deferred calls, execute them
	if v.currFrame.HasDeferredCalls() {
		if deferredCall := v.currFrame.DeferredPop(); deferredCall != nil {
			// Prepare frame for deferred call
			deferredFrame := v.prepareForCall(deferredCall, 0, false)
			// Mark as returning to an unwinding parent frame (empty return values on recovery)
			deferredFrame.SaveParentReturnValues([]objects.IObject{})
			return
		}
	}

	// No more deferred calls in this frame, move to parent
	v.currFrame.ClearPanicValue()
	if v.frames.CanMovePrevious() {
		// Move to previous frame
		v.frames.MovePrevious()
		prevFrame := v.frames.Previous()
		v.currFrame = prevFrame

		// Continue unwinding in parent frame
		v.unwindPanic(value)
	} else {
		// Reached root frame without recovery - this is an unhandled panic
		v.Shutdown(fmt.Errorf("panic: %v", value))
	}
}

// Return concludes the execution of the current frame and handles return values, including handling deferred calls.
// If deferred calls are present, prepares the frame for execution of the first deferred call without immediate execution.
// Saves return values in the parent frame during 'defer' execution chains and recursively processes parent returns.
// Defaults to standard frame return if no deferred calls or chaining is present.
func (v *Core) Return(returnValues []objects.IObject) {
	// CASE 1: We are in a frame that is ending AND has pending 'defer' calls.
	if v.currFrame.HasDeferredCalls() {
		if deferredCall := v.currFrame.DeferredPop(); deferredCall != nil {
			// Prepare a frame for 'defer' call but don't execute it yet.
			deferredFrame := v.prepareForCall(deferredCall, 0, false)
			// Save return values of the current frame (parent) in a new 'defer' call frame. This creates the chain link.
			deferredFrame.SaveParentReturnValues(returnValues)
			// Break function. Core will execute the 'defer' call in the next cycle.
			return
		}
	}

	// Named results: once its deferred calls have run, a function returns the current
	// values of its named result variables, which a deferred call may have changed
	// (e.g. setting err after recover), as in Go. This also covers the clean return
	// of a frame that recovered from a panic.
	if slots := v.currFrame.compiledFunction.NamedResults(); len(slots) > 0 {
		returnValues = v.namedResultValues(slots)
	}

	// CASE 2: We are in a frame that just finished (e.g. 'defer' closure) and must restore its parent's return flow.
	if v.currFrame.HasParentReturnValues() {
		savedReturnValues := v.currFrame.PopParentReturnValues()
		// A. Finalize the return of the current frame ('defer' frame).
		v.returnApply(returnValues)
		// B. Now that we're back in the parent frame: if the parent was panicking and
		//    the deferred call did NOT recover, continue unwinding the panic; if it DID
		//    recover, complete the parent's return cleanly without leaking the panic value.
		if panicVal := v.currFrame.GetPanicValue(); panicVal != nil {
			v.currFrame.ClearPanicValue()
			v.unwindPanic(panicVal)
			return
		}
		v.Return(savedReturnValues)
	} else {
		// CASE 3: Standard return. No, pending 'defer' calls, and we're not inside a 'defer' chain.
		v.returnApply(returnValues)
	}
}

// namedResultValues reads the named result variables of the current frame (see
// objects.Func.SetNamedResults: a negative slot is a boxed variable, held in a cell).
// Like the values popped by OpReturn, the last result comes first.
func (v *Core) namedResultValues(slots []int) []objects.IObject {
	bp := v.currFrame.BasePointer()
	n := len(slots)
	out := make([]objects.IObject, n)
	for i, slot := range slots {
		boxed := slot < 0
		if boxed {
			slot = -slot - 1
		}
		val := v.stack.PeekAbsolute(uint(bp + slot))
		if cell, ok := val.(*objects.ObjectPointer); ok && boxed {
			val = *cell.Value()
		}
		out[n-1-i] = val
	}
	return out
}

func (v *Core) returnApply(returnValues []objects.IObject) {
	shutdown := false
	prevIp := v.currFrame.SavedIP()
	leavingFrameBasePointer := v.currFrame.BasePointer()
	leavingCalleeSlot := v.currFrame.CalleeSlot()
	leavingFrameId := v.currFrame.Id()

	// Function arguments belong to the caller and should not be released when the function ends.
	numArgs := v.currFrame.NumParameters()
	totalArgs := numArgs + len(returnValues)
	var objectsToPreserve []objects.IObject

	if totalArgs > 0 {
		// Create a combined list, pre-allocating capacity for efficiency
		objectsToPreserve = make([]objects.IObject, 0, totalArgs)
		for _, obj := range returnValues {
			if obj.Frame() != objects.FrameStatic {
				objectsToPreserve = append(objectsToPreserve, obj)
			}
		}
		// add arguments which are located at the start of the current frame
		for i := 0; i < numArgs; i++ {
			obj := v.stack.PeekAbsolute(uint(leavingFrameBasePointer + i))
			if obj.Frame() != objects.FrameStatic {
				objectsToPreserve = append(objectsToPreserve, obj)
			}
		}
	}

	v.stack.ReleaseObjects(leavingFrameId, leavingFrameBasePointer, int(v.stack.StackPointer()), objectsToPreserve)

	if v.frames.CanMovePrevious() {
		v.frames.MovePrevious()
		v.currFrame = v.frames.Previous()
		v.ip = prevIp
	} else {
		shutdown = true
	}

	// Drop the frame and, for a frame opened by a call, the callee object below it:
	// the results take its place, on top of whatever the caller had pending.
	newSp := leavingFrameBasePointer
	if leavingCalleeSlot {
		newSp--
	}
	v.stack.SetStackPointer(uint(newSp))

	if lRet := len(returnValues); lRet > 0 {
		for i := lRet - 1; i >= 0; i-- {
			v.stack.Push(returnValues[i])
		}
	} else {
		v.stack.Push(v.gk.UndefinedValue())
	}

	if shutdown {
		v.Shutdown(nil)
	}
}

// ReseIp resets the instruction pointer of the virtual machine to its initial reset state defined by `resetIp`.
func (v *Core) ReseIp() {
	v.ip = resetIp
}

// GetReturnValue returns the value from the top of the stack as an interface value.
func (v *Core) GetReturnValue(idx int) interface{} {
	obj := v.stack.PeekAbsolute(uint(idx))
	if obj == nil {
		return nil
	}
	return obj.AsInterface()
}

// GetReturnValues returns the values from the top of the stack as an array of interface values.
func (v *Core) GetReturnValues() []interface{} {
	values := v.stack.StackPointer()
	if values == 0 {
		return nil
	}
	out := make([]interface{}, values)
	for x := 0; x < int(values); x++ {
		out[x] = v.GetReturnValue(x)
	}
	return out
}

// Rewrite updates the global function mapping with the given JIT-compiled function for the specified identifier.
func (v *Core) Rewrite(id uint, jit *objects.FuncJit) error {
	return v.globals.Set(id, jit)
}

// Reset reinitializes the Core's state, including the instruction pointer, stack, and frame data.
func (v *Core) Reset() {
	v.ip = resetIp
	v.ClearWaitChans()
	v.stack.Reset()
	v.frames.Reset()
}

// Initialize sets up the initial state of the virtual machine and prepares it to execute the given main function.
func (v *Core) Initialize(runningIndex int, mainFn *objects.Func, args []objects.IObject) error {
	v.Reset()
	v.runningIndex = runningIndex
	v.currFrame = v.frames.Head()
	v.currFrame.Bind(v.ip, mainFn, 0, false)
	v.stack.SetStackPointer(uint(v.currFrame.NumLocals()))
	if v.currFrame.NumParameters() != len(args) {
		return fmt.Errorf("[%s] wrong number of arguments provided: want=%d, got=%d", mainFn.Name(), v.currFrame.NumParameters(), len(args))
	}
	for idx, arg := range args {
		v.stack.SetAbsolute(uint(idx), arg)
	}
	return nil
}

// Update sets the running index of the Core instance to the provided value.
func (v *Core) Update(runningIndex int) {
	v.runningIndex = runningIndex
}

// Finalize cleans up resources by releasing all stack items and resetting the running index to its initial state.
func (v *Core) Finalize() int {
	v.stack.ReleaseAll()
	runningIndex := v.runningIndex
	v.runningIndex = -1
	return runningIndex
}

// Execute processes the current instruction in the Core, updating the instruction pointer and executing the decoded operation.
func (v *Core) Execute() {
	v.ipStart = v.ip
	opcode, headerSize := v.currFrame.Fetch(v.ip)
	decoder := v.sequencer[opcode&v.sequencerMask]
	v.ip += headerSize + decoder.OperandsSize() - 1 //zero-based index
	decoder.DecodeReverse(v.currFrame, v.ip)
	v.ip++ //next instruction
	decoder.Execute()
}

// callCompiled sets up a new execution frame for a compiled function and manages stack allocation for local variables.
// Callee specifies the compiled function to be executed, and numArgs determines the number of arguments passed.
// It reserves stack space for all local variables and adjusts the instruction pointer accordingly.
func (v *Core) prepareForCall(callee *objects.Func, numArgs int, calleeSlot bool) *Frame {
	// 1. The new frame starts at its arguments, which are already on top of the stack.
	//	Anchoring it to the caller's locals instead would overwrite the operands the
	//	caller still has pending (e.g. fmt.Println(f() + 1), a() != 1 || b() != 2).
	bp := int(v.stack.StackPointer()) - numArgs

	// 2. Advance to the next frame
	v.currFrame = v.frames.Current()
	v.frames.MoveNext()

	// 3. Bind the new frame to function and basePointer
	v.currFrame.Bind(v.GetIp(), callee, bp, calleeSlot)

	// 4. Set stack pointer to include arguments and space for new locals
	end := uint(bp + numArgs + callee.NumLocals())
	v.stack.SetStackPointer(end)
	v.stack.ClearRange(uint(bp+numArgs), end)
	v.ReseIp()

	return v.currFrame
}

// SourcePos returns the source code position corresponding to the current instruction pointer in the execution frame.
func (v *Core) SourcePos() int {
	return v.currFrame.SourcePos(int(v.ip) - 1)
}

// FramesUnroll retrieves and returns all the frames in the current execution context as a slice of Frame pointers.
func (v *Core) FramesUnroll() []*Frame {
	return v.frames.Unroll()
}

// FramesMax returns the maximum frame index accessed during execution as a uint64.
func (v *Core) FramesMax() uint64 {
	return uint64(v.frames.Max())
}

// Print writes the representation of the stack to the provided io.Writer.
func (v *Core) Print(writer io.Writer) {
	_, _ = fmt.Fprintf(writer, "------------- Stack Core: %d -------------\n", v.Id())
	v.stack.Print(writer)
}

// BlockCurrentCore suspends the execution of the current core and moves it to the blocked queue.
func (v *Core) BlockCurrentCore() {
	if v.blockSignal != nil {
		v.blockSignal(v.id)
	}
}

// WakeCore resumes a previously blocked core, adding it back to the running queue.
// Returns true if the core was blocked and resumed, or false if it was not blocked.
func (v *Core) WakeCore(id uint) bool {
	if v.wakeSignal != nil {
		return v.wakeSignal(id)
	}
	return false
}

// TrackWaitChan records a channel's data structure on which this core is waiting
// (e.g. during a multi-channel select), so all sibling wait-queue registrations
// can be scrubbed synchronously as soon as the core is woken.
func (v *Core) TrackWaitChan(chData *objects.ChanData) {
	if chData == nil {
		return
	}
	v.waitChans = append(v.waitChans, chData)
}

// ClearWaitChans removes this core's ID from all tracked channel wait queues and resets the list.
func (v *Core) ClearWaitChans() {
	for i, chData := range v.waitChans {
		chData.RemoveSend(v.id)
		chData.RemoveRecv(v.id)
		v.waitChans[i] = nil
	}
	v.waitChans = v.waitChans[:0]
}

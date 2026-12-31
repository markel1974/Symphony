package objects

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"io"
	"reflect"
	"strings"
)

const (
	ArrayType = "array"
)

func init() {
	gob.Register(&Array{})
}

// Array represents a collection of IObject elements, providing methods for manipulation, indexing, and iteration.
type Array struct {
	IAllocator
	data []IObject
	// fixed marks a Go array ([N]T) rather than a slice: a value, copied on
	// assignment like a struct (see ValueCopy).
	fixed bool
	// shared marks an array whose storage other arrays use too (s[a:b],
	// append within the capacity): releasing it must not release the
	// elements, which the others still hold.
	shared bool
}

// NewArray creates and returns a new Array object initialized with the provided slice of IObject elements.
func newArray(allocator IAllocator, value []IObject) IObject {
	if len(value) > MaxArrayLen {
		value = value[0:MaxArrayLen]
	}
	return &Array{
		IAllocator: allocator,
		data:       value,
	}
}

// setAllocator sets the allocator for the instance, defining its memory management and lifecycle behavior.
func (o *Array) setAllocator(allocator IAllocator) {
	o.IAllocator = allocator
}

// Setup initializes the Array with a specific frame and truncates the input slice if it exceeds MaxArrayLen.
func (o *Array) Setup(frame int, v []IObject) {
	o.setFrame(frame)
	o.fixed = false
	o.shared = false
	if len(v) > MaxArrayLen {
		v = v[0:MaxArrayLen]
	}
	o.data = v
}

// AsInterface converts the object into a generic interface{} type and returns the underlying data.
func (o *Array) AsInterface() interface{} {
	res := make([]interface{}, len(o.data))
	for i, val := range o.data {
		res[i] = val.AsInterface()
	}
	return res
}

// AsValue converts the Array's elements to a slice of reflect.Value and returns it as a reflect.Value.
func (o *Array) AsValue(target reflect.Type) (reflect.Value, bool) {
	return _reflect(o, target)
}

// AsBool returns true if the array is not empty, otherwise false.
func (o *Array) AsBool() bool {
	return len(o.data) > 0
}

// AsInt64 returns the len of the array as an int64 data.
func (o *Array) AsInt64() int64 {
	return int64(len(o.data))
}

// AsFloat64 returns the len of the array as an int64 data.
func (o *Array) AsFloat64() float64 {
	return float64(len(o.data))
}

// AsBytes converts the object elements into a single concatenated slice of bytes by calling AsBytes on each element.
func (o *Array) AsBytes() []byte {
	var elements []byte
	for _, e := range o.data {
		elements = append(elements, e.AsBytes()...)
	}
	return elements
}

// AsString returns a string representation of the Array, formatting its elements in a comma-separated list enclosed in brackets.
func (o *Array) AsString() string {
	var elements []string
	for _, e := range o.data {
		elements = append(elements, e.AsString())
	}
	return strings.Join(elements, ";")
}

// AssignValue assigns the elements of another Array to the current Array if the input is of type *Array, otherwise returns an error.
func (o *Array) AssignValue(v IObject) error {
	target, ok := v.(*Array)
	if !ok {
		return ErrNotAssignable
	}
	o.Assign(target.data)
	return nil
}

// Nil checks if the object is nil and always returns false.
func (o *Array) Nil() bool {
	return false
}

// Call executes the Array instance as a callable object, passing the given arguments, and returns the result or an error.
func (o *Array) Call(_ int, _ ...IObject) (retCount uint, ret IObject, err error) {
	return 0, nil, nil
}

// TypeName returns the string "array", representing the type name of the Array object.
func (o *Array) TypeName() string {
	return ArrayType
}

// ForEach applies the provided function `fn` to each element of the array, passing the index and the object as arguments.
func (o *Array) ForEach(fn func(x int, obj IObject)) {
	for x, v := range o.data {
		fn(x, v)
	}
}

// CopyRange creates and returns a subset of the Array's data as a new slice from the specified start to end indices.
func (o *Array) CopyRange(start uint, end uint) []IObject {
	if start > end || end > uint(len(o.data)) {
		return []IObject{}
	}
	ret := make([]IObject, end-start)
	copy(ret, o.data[start:end])
	return ret
}

// Index returns the element at the specified Index in the Array, or an error if the Index is out of bounds.
func (o *Array) Index(index int) (IObject, error) {
	if index < 0 || index >= len(o.data) {
		return nil, ErrIndexOutOfBounds
	}
	return o.data[index], nil
}

// Length returns the number of elements in the Array.
func (o *Array) Length() int {
	return len(o.data)
}

// SetValue assigns a given IObject data to the specified Index in the Array if the Index is within bounds
func (o *Array) SetValue(idx int, elem IObject) {
	if idx < 0 || idx >= len(o.data) {
		return
	}
	elem.AddRef()
	o.data[idx] = elem
}

// Append adds an element to the end of the Array.
func (o *Array) Append(elem IObject) {
	if len(o.data) >= MaxArrayLen {
		return
	}
	elem.AddRef()
	o.data = append(o.data, elem)
}

// Assign replaces the current slice of elements with the provided slice.
func (o *Array) Assign(v []IObject) {
	if len(v) > MaxArrayLen {
		v = v[0:MaxArrayLen]
	}
	o.data = v
}

// LogicalOp performs a logical operation on the array using the given operator and operand, returning an error if invalid.
func (o *Array) LogicalOp(_ int, op LogicalOperator, rhsIn IObject) (IObject, error) {
	if rhsIn.Nil() {
		ret, err := logicalOpNil(op)
		return o.GateKeeper().FromBoolError(ret, err)
	}
	// Go array comparison ([N]T): equal when all elements are equal.
	if rhs, ok := rhsIn.(*Array); ok && o.fixed && rhs.fixed {
		switch op {
		case OperatorLogicalEq:
			return o.GateKeeper().FromBoolError(o.Equals(rhs), nil)
		case OperatorLogicalNotEq:
			return o.GateKeeper().FromBoolError(!o.Equals(rhs), nil)
		}
	}
	return nil, ErrInvalidOperator
}

// ArithmeticOp performs arithmetic operations between the current Array and another Array based on the specified operator.
func (o *Array) ArithmeticOp(frame int, op ArithmeticOperator, rhsIn IObject) (IObject, error) {
	switch op {
	case OperatorAdd:
		switch rhs := rhsIn.(type) {
		case *Bool, *Int, *Float, *Char, *String:
			if len(o.data)+rhsIn.Length() > MaxArrayLen {
				return nil, ErrLimitExceed
			}
			return o.GateKeeper().NewArray(frame, append(o.data, rhsIn)), nil
		case *Array:
			if len(rhs.data) == 0 {
				return o, nil
			}
			if len(o.data)+len(rhs.data) > MaxArrayLen {
				return nil, ErrLimitExceed
			}
			return o.GateKeeper().NewArray(frame, append(o.data, rhs.data...)), nil
		}
	default:
		return nil, ErrInvalidOperator
	}
	return nil, ErrInvalidOperator
}

// UnaryOp applies a unary operation on the Array and returns an error indicating an invalid operation.
func (o *Array) UnaryOp(_ int, _ UnaryOperator) (IObject, error) {
	return nil, ErrInvalidOperator
}

// Copy creates and returns a deep copy of the Array and its elements.
func (o *Array) Copy(frame int, depth int) IObject {
	var c []IObject
	for _, elem := range o.data {
		if depth >= MaxDepth {
			break
		}
		c = append(c, elem.Copy(frame, depth+1))
	}
	a := o.GateKeeper().NewArray(frame, c).(*Array)
	a.fixed = o.fixed
	return a
}

// Falsy returns true if the array is empty, otherwise false.
func (o *Array) Falsy() bool {
	return len(o.data) == 0
}

// Equals compare the current Array with another IObject and return true if they have equivalent data and order.
func (o *Array) Equals(in IObject) bool {
	var xVal []IObject
	switch x := in.(type) {
	case *Array:
		xVal = x.data
	default:
		return false
	}
	if len(o.data) != len(xVal) {
		return false
	}
	for i, e := range o.data {
		if !e.Equals(xVal[i]) {
			return false
		}
	}
	return true
}

// IndexGet retrieves the element at the given Index from the Array. Returns an error if the Index type is invalid or out of bounds.
func (o *Array) IndexGet(_ int, index IObject) (IObject, error) {
	idx := index.AsInt64()
	if idx < 0 || idx >= int64(len(o.data)) {
		return o.GateKeeper().UndefinedValue(), ErrIndexOutOfBounds
	}
	return o.data[idx], nil
}

// IndexSet assigns a given data to the specified Index in the array, returning an error if the operation is invalid.
func (o *Array) IndexSet(index IObject, value IObject) error {
	idx := index.AsInt64()
	if idx < 0 || idx >= int64(len(o.data)) {
		return ErrIndexOutOfBounds
	}
	// the array holds a reference, as Map and Struct do: the value must outlive
	// the frame that created it (xs[0] = v in a callee)
	if old := o.data[idx]; old != nil {
		old.ReleaseRef()
	}
	value.AddRef()
	o.data[idx] = value
	return nil
}

// Count returns the total number of elements in the instance and its sub-elements.
func (o *Array) Count() int {
	counter := 0
	for _, v := range o.data {
		counter += v.Count()
	}
	return counter
}

// Iterable checks if the Array is iterable and always returns true.
func (o *Array) Iterable() bool {
	return true
}

// Iterate returns an IIterator for the Array instance, allowing sequential access to its elements.
func (o *Array) Iterate(frame int) IIterator {
	return o.GateKeeper().NewArrayIterator(frame, o.data, 0)
}

// GobEncode serializes the Array's data into a byte slice using gob encoding and returns the result or an error.
func (o *Array) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(o.data); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.fixed); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GobDecode decodes the provided byte slice into the Array's data field using the gob package.
func (o *Array) GobDecode(data []byte) error {
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	if err := decoder.Decode(&o.data); err != nil {
		return err
	}
	// fixed was added later: data encoded before it has no such value
	if err := decoder.Decode(&o.fixed); err != nil && err != io.EOF {
		return err
	}
	return nil
}

// Slice returns s[low:high:max] (max < 0 when not given): a slice sharing the
// storage of s, as in Go. The bounds must satisfy 0 <= low <= high <= max <= cap(s).
func (o *Array) Slice(frame int, low int, high int, max int) (IObject, error) {
	c := cap(o.data)
	if max < 0 {
		max = c
	}
	if low < 0 || high < low || max < high || max > c {
		if max > c {
			return nil, fmt.Errorf("slice bounds out of range [::%d] with capacity %d", max, c)
		}
		if high > max {
			return nil, fmt.Errorf("slice bounds out of range [:%d] with capacity %d", high, max)
		}
		return nil, fmt.Errorf("slice bounds out of range [%d:%d]", low, high)
	}
	o.shared = true
	s := o.GateKeeper().NewArray(frame, o.data[low:high:max]).(*Array)
	s.shared = true
	return s, nil
}

// AppendValues returns append(s, values...): a new slice, which shares the
// storage of s while it has room (cap(s) is not exceeded), as in Go; s itself
// is unchanged.
func (o *Array) AppendValues(frame int, values []IObject) IObject {
	old := o.data
	if len(old)+len(values) > MaxArrayLen {
		values = values[:max(0, MaxArrayLen-len(old))]
	}
	grown := len(old)+len(values) > cap(old)
	data := append(old, values...)
	for _, v := range values {
		v.AddRef()
	}
	out := o.GateKeeper().NewArray(frame, data).(*Array)
	if grown {
		// new storage holding the old elements as well: one more holder each
		for _, v := range old {
			if v != nil && v.Frame() != FrameStatic {
				v.AddRef()
			}
		}
	} else {
		o.shared = true
		out.shared = true
	}
	return out
}

// Fixed reports whether the array is a Go array ([N]T), a value, rather than a slice.
func (o *Array) Fixed() bool {
	return o.fixed
}

// Capacity returns the capacity of the slice (the length of an array).
func (o *Array) Capacity() int {
	if o.fixed {
		return len(o.data)
	}
	return cap(o.data)
}

// ValueCopy returns a copy of an array ([N]T): Go arrays are values. Its struct
// and array elements are copied too, the others (slices, maps, pointers...)
// shared. A slice is returned as is.
func (o *Array) ValueCopy(frame int) IObject {
	if !o.fixed {
		return o
	}
	c := make([]IObject, len(o.data))
	for i, v := range o.data {
		c[i] = ValueCopyOf(frame, v)
	}
	a := o.GateKeeper().NewArray(frame, c).(*Array)
	a.fixed = true
	return a
}

// FillZero sets the elements never assigned (make([]T, n)) to the zero value
// of T, a copy each when T is a struct or an array.
func (o *Array) FillZero(frame int, zero IObject) {
	for i, v := range o.data {
		if v == nil {
			o.data[i] = ValueCopyOf(frame, zero)
		}
	}
}

// MakeFixed turns the array into a Go array of n elements, the missing ones
// (a literal [n]T{a, b} lists fewer) set to the zero value.
func (o *Array) MakeFixed(frame int, n int, zero IObject) {
	for len(o.data) < n {
		o.data = append(o.data, ValueCopyOf(frame, zero))
	}
	o.data = o.data[:n:n] // an array has no spare capacity (cap(a[:]) == n)
	o.fixed = true
}

// ElementAddress returns a pointer to element idx, &a[i]: it refers to the
// element's storage, so writes through either are seen by both.
func (o *Array) ElementAddress(frame int, idx int) (IObject, error) {
	if idx < 0 || idx >= len(o.data) {
		return nil, ErrIndexOutOfBounds
	}
	return o.GateKeeper().NewObjectPointer(frame, &o.data[idx]), nil
}

// ValueCopyOf returns v as Go assigns it: a copy for a struct or an array
// ([N]T), the value itself (with one more reference) otherwise.
func ValueCopyOf(frame int, v IObject) IObject {
	switch x := v.(type) {
	case *Struct:
		return x.ValueCopy(frame)
	case *Array:
		if x.fixed {
			return x.ValueCopy(frame)
		}
	}
	v.AddRef()
	return v
}

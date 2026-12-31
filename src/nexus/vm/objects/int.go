package objects

import (
	"bytes"
	"encoding/binary"
	"encoding/gob"
	"io"
	"reflect"
	"strconv"
)

const (
	IntType = "int"
)

func init() {
	gob.Register(&Int{})
}

// Int represents an integer type with a 64-bit Code and methods for operations, equality, and object behavior.
type Int struct {
	IAllocator
	data int64
	// kind is the Go integer type of the value: the results of its operations
	// are reduced to its width (uint8(255)+1 == 0). A uint64 holds its bits.
	kind IntKind
}

// NewInt creates and returns a new instance of the Int struct initialized with the specified int64 Code.
func newInt(allocator IAllocator, value int64) IObject {
	return &Int{
		IAllocator: allocator,
		data:       value,
	}
}

// setAllocator sets the allocator for the instance, defining its memory management and lifecycle behavior.
func (o *Int) setAllocator(allocator IAllocator) {
	o.IAllocator = allocator
}

// Setup initializes an Int object, setting its frame and int64 data.
func (o *Int) Setup(frame int, v int64) {
	o.setFrame(frame)
	o.data = v
	o.kind = IntKindInt
}

// Kind returns the Go integer type of the value.
func (o *Int) Kind() IntKind {
	return o.kind
}

// WithValue returns an Int of the same type holding v, reduced to its width.
func (o *Int) WithValue(frame int, v int64) IObject {
	return NewIntKind(o.GateKeeper(), frame, v, o.kind)
}

// AsInterface converts the object into a generic interface{} type and returns the underlying data.
func (o *Int) AsInterface() interface{} {
	switch o.kind {
	case IntKindInt8:
		return int8(o.data)
	case IntKindInt16:
		return int16(o.data)
	case IntKindInt32:
		return int32(o.data)
	case IntKindUint8:
		return uint8(o.data)
	case IntKindUint16:
		return uint16(o.data)
	case IntKindUint32:
		return uint32(o.data)
	case IntKindUint64:
		return uint64(o.data)
	}
	return o.data
}

// AsValue attempts to convert the object to a reflect.Value of the specified target type. Returns the result and success status.
func (o *Int) AsValue(target reflect.Type) (reflect.Value, bool) {
	return _reflect(o, target)
}

// AsBool converts the integer Code to a boolean, returning true if the Code is non-zero, otherwise false.
func (o *Int) AsBool() bool {
	return o.data != 0
}

// AsInt64 returns the len of the array as an int64 Code.
func (o *Int) AsInt64() int64 {
	return o.data
}

// AsFloat64 returns the len of the array as an int64 Code.
func (o *Int) AsFloat64() float64 {
	if o.kind == IntKindUint64 {
		return float64(uint64(o.data))
	}
	return float64(o.data)
}

// AsBytes converts the object elements into a single concatenated slice of bytes by calling AsBytes on each element.
func (o *Int) AsBytes() []byte {
	b := make([]byte, 8)
	binary.LittleEndian.PutUint64(b, uint64(o.data))
	return b
}

// AsString returns the string representation of the Int Code using base 10 format.
func (o *Int) AsString() string {
	if o.kind == IntKindUint64 {
		return strconv.FormatUint(uint64(o.data), 10)
	}
	return strconv.FormatInt(o.data, 10)
}

// AssignValue assigns the Code of another IObject to the current Int object if the type is compatible, otherwise returns an error.
func (o *Int) AssignValue(v IObject) error {
	target, ok := v.(*Int)
	if !ok {
		return ErrNotAssignable
	}
	o.data = target.data
	o.kind = target.kind
	return nil
}

// Nil checks if the object is nil and always returns false.
func (o *Int) Nil() bool {
	return false
}

// IndexGet attempts to retrieve a Code at the given index and returns an error if the object is not indexable.
func (o *Int) IndexGet(_ int, _ IObject) (IObject, error) {
	return o.GateKeeper().UndefinedValue(), ErrIndexNotIndexable
}

// IndexSet attempts to assign a Code to an index in the object but always returns ErrIndexUnsupported,
// as this operation is unsupported.
func (o *Int) IndexSet(_, _ IObject) error {
	return ErrIndexUnsupported
}

// Iterate returns an IIterator to traverse over the elements of the object. If iteration is not supported, it returns nil.
func (o *Int) Iterate(_ int) IIterator {
	return nil
}

// Iterable determines if the object can be iterated over and returns false for this implementation.
func (o *Int) Iterable() bool {
	return false
}

// Call invokes the Object with the provided arguments, returning a result object and an error, if any.
func (o *Int) Call(_ int, _ ...IObject) (retCount uint, ret IObject, err error) {
	return 0, nil, nil
}

// Length returns the len of the Int object.
func (o *Int) Length() int {
	return 0
}

// Value returns the underlying int64 Code of the Int object.
func (o *Int) Value() int64 {
	return o.data
}

// SetValue sets the underlying int64 Code of the Int object.
func (o *Int) SetValue(value int64) {
	o.data = value
}

// TypeName returns the name of the type as a string, which is "int" for this object.
func (o *Int) TypeName() string {
	return IntType
}

// LogicalOp performs a logical operation between the object's Code and a given operand, using the specified operator.
func (o *Int) LogicalOp(_ int, op LogicalOperator, rhsIn IObject) (IObject, error) {
	if rhsIn.Nil() {
		ret, err := logicalOpNil(op)
		return o.GateKeeper().FromBoolError(ret, err)
	}
	switch rhs := rhsIn.(type) {
	case *Float: // an untyped constant compared with a float
		ret, err := logicalOpFloat64(o.AsFloat64(), op, rhs.data)
		return o.GateKeeper().FromBoolError(ret, err)
	case *Int:
		if o.kind == IntKindUint64 || rhs.kind == IntKindUint64 {
			// unsigned order: flipping the sign bit maps it onto the signed one
			ret, err := logicalOpInt64(o.data^minInt64, op, rhs.data^minInt64)
			return o.GateKeeper().FromBoolError(ret, err)
		}
		ret, err := logicalOpInt64(o.data, op, rhs.data)
		return o.GateKeeper().FromBoolError(ret, err)
	}
	ret, err := logicalOpInt64(o.data, op, rhsIn.AsInt64())
	return o.GateKeeper().FromBoolError(ret, err)
}

// ArithmeticOp performs a binary arithmetic operation on the Int object using the specified operator and right-hand operand.
func (o *Int) ArithmeticOp(frame int, op ArithmeticOperator, rhsIn IObject) (IObject, error) {
	kind := o.kind
	var rhs int64
	switch r := rhsIn.(type) {
	case *Int:
		rhs = r.data
		if kind == IntKindInt && op != OperatorShl && op != OperatorShr {
			kind = r.kind // an untyped constant takes the type of the other operand
		}
	case *Float: // an untyped constant with a float operand: a float operation
		return floatResult(o.GateKeeper(), frame, o.AsFloat64(), op, r.data, r.single)
	default:
		rhs = rhsIn.AsInt64()
	}
	var ret int64
	var err error
	if kind == IntKindUint64 {
		ret, err = arithmeticOpUint64(uint64(o.data), op, uint64(rhs))
	} else {
		ret, err = arithmeticOpInt64(o.data, op, rhs)
	}
	if err != nil {
		return nil, err
	}
	if kind == IntKindInt {
		if ret == o.data && o.kind == IntKindInt {
			return o, nil
		}
		return o.GateKeeper().NewInt(frame, ret), nil
	}
	ret = wrapInt(ret, kind)
	if ret == o.data && kind == o.kind {
		return o, nil
	}
	return NewIntKind(o.GateKeeper(), frame, ret, kind), nil
}

// UnaryOp performs a unary operation on the Int object using the specified UnaryOperator. Returns a new object or an error.
func (o *Int) UnaryOp(frame int, op UnaryOperator) (IObject, error) {
	val, err := unaryOpInt64(op, o.data)
	if err != nil {
		return nil, err
	}
	return o.WithValue(frame, val), nil
}

// Copy creates and returns a new instance of the Int object with the same Code as the current instance.
func (o *Int) Copy(frame int, _ int) IObject {
	return NewIntKind(o.GateKeeper(), frame, o.data, o.kind)
}

// Falsy checks whether the integer Code is considered falsy. Returns true if the Code is 0, otherwise false.
func (o *Int) Falsy() bool {
	return o.data == 0
}

// Equals checks if the current Int object is equal to another IObject of type Int by comparing their Code.
func (o *Int) Equals(x IObject) bool {
	t, ok := x.(*Int)
	if !ok {
		return false
	}
	return o.data == t.data && o.kind == t.kind
}

// Count returns the total number of elements in the instance and its sub-elements.
func (o *Int) Count() int {
	return 1
}

// GobEncode serializes the Int's data into a byte slice using gob encoding and returns the result or an error.
func (o *Int) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(o.data); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.kind); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GobDecode decodes the provided byte slice into the Int's data field using the gob package.
func (o *Int) GobDecode(data []byte) error {
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	if err := decoder.Decode(&o.data); err != nil {
		return err
	}
	// kind was added later: data encoded before it has no such value
	if err := decoder.Decode(&o.kind); err != nil && err != io.EOF {
		return err
	}
	return nil
}

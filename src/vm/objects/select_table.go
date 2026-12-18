package objects

import (
	"bytes"
	"encoding/gob"
	"reflect"
)

func init() {
	gob.Register(&SelectTable{})
}

// SelectTableType represents the constant type name for select table objects.
const (
	SelectTableType = "select_table"
)

// Select table encoding layout. The table is a flat byte slice built by the
// compiler and parsed by the OpSelect executor. All offsets are relative to
// the start of the table.
const (
	// SelectTableHeaderLen is the size in bytes of the table header:
	// caseCount (uint32, little endian).
	SelectTableHeaderLen = 4

	// SelectTableCaseLen is the size in bytes of a single case entry.
	SelectTableCaseLen = 9

	// Field offsets within a case entry (relative to the case start).
	SelectCaseIsSendOffset    = 0
	SelectCaseIsDefaultOffset = 1
	SelectCaseLocalIdxOffset  = 2
	SelectCaseBodyIpOffset    = 5
)

// SelectTableLen returns the total byte length of a select table with the
// given number of cases.
func SelectTableLen(caseCount int) int {
	return SelectTableHeaderLen + caseCount*SelectTableCaseLen
}

// SelectTable represents a data structure for managing select operations in a virtual machine context.
// It embeds Object and provides behaviors like indexing, iteration, and binary operations.
type SelectTable struct {
	IAllocator
	data []byte
}

// newSelectTable creates and returns a new SelectTable object initialized with the provided byte slice.
func newSelectTable(allocator IAllocator, value []byte) IObject {
	if len(value) > MaxBytesLen {
		value = value[0:MaxBytesLen]
	}
	return &SelectTable{
		IAllocator: allocator,
		data:       value,
	}
}

// setAllocator sets the allocator for the instance, defining its memory management and lifecycle behavior.
func (o *SelectTable) setAllocator(allocator IAllocator) {
	o.IAllocator = allocator
}

// Setup initializes the SelectTable with a specific frame and truncates the input slice if it exceeds MaxBytesLen.
func (o *SelectTable) Setup(frame int, v []byte) {
	o.setFrame(frame)
	if len(v) > MaxBytesLen {
		v = v[0:MaxBytesLen]
	}
	o.data = v
}

// AsBool returns true if the object is not empty, otherwise false.
func (o *SelectTable) AsBool() bool {
	return len(o.data) > 0
}

// AsInterface converts the object into a generic interface{} type and returns the underlying data.
func (o *SelectTable) AsInterface() interface{} {
	return o.data
}

// AsValue attempts to convert the SelectTable object into a reflect.Value matching the given target type. Returns success status.
func (o *SelectTable) AsValue(target reflect.Type) (reflect.Value, bool) {
	if target.Kind() == reflect.ValueOf(o.data).Kind() {
		return reflect.ValueOf(o.data), true
	}
	return reflect.Value{}, false
}

// AsInt64 returns the len of the array as an int64 data.
func (o *SelectTable) AsInt64() int64 {
	return int64(len(o.data))
}

// AsFloat64 returns the len of the array as an int64 data.
func (o *SelectTable) AsFloat64() float64 {
	return float64(len(o.data))
}

// AsBytes converts the object elements into a single concatenated slice of bytes by calling AsBytes on each element.
func (o *SelectTable) AsBytes() []byte {
	return o.data
}

// AsString returns the string representation of the SelectTable object by converting its underlying byte slice to a string.
func (o *SelectTable) AsString() string {
	return string(o.data)
}

// AssignValue assigns the data from another `SelectTable` object to the current instance, returning an error if the types are incompatible.
func (o *SelectTable) AssignValue(v IObject) error {
	target, ok := v.(*SelectTable)
	if !ok {
		return ErrNotAssignable
	}
	o.data = target.data
	return nil
}

// Nil checks if the object is nil and always returns false.
func (o *SelectTable) Nil() bool {
	return false
}

// IndexSet attempts to assign a data to an index in the object but always returns ErrIndexUnsupported,
// as this operation is unsupported.
func (o *SelectTable) IndexSet(_, _ IObject) (err error) {
	return ErrIndexUnsupported
}

// Call invokes the Object with the provided arguments, returning a result object and an error, if any.
func (o *SelectTable) Call(_ int, _ ...IObject) (retCount uint, ret IObject, err error) {
	return 0, nil, nil
}

// Length returns the len of the SelectTable object, which is the number of bytes in the underlying byte slice.
func (o *SelectTable) Length() int {
	return len(o.data)
}

// GetValue returns the underlying byte slice of the SelectTable object.
func (o *SelectTable) GetValue() []byte {
	return o.data
}

// TypeName returns the name of the type as a string, which is "select_table".
func (o *SelectTable) TypeName() string {
	return SelectTableType
}

// ArithmeticOp performs an arithmetic operation on the SelectTable object using the specified operator and operand.
// Returns the result of the operation or an error if the operation is invalid or exceeds limitations.
func (o *SelectTable) ArithmeticOp(frame int, op ArithmeticOperator, in IObject) (IObject, error) {
	switch op {
	case OperatorAdd:
		switch rhs := in.(type) {
		case *SelectTable:
			if len(o.data)+len(rhs.data) > MaxBytesLen {
				return nil, ErrLimitExceed
			}
			return o.GateKeeper().NewSelectTable(frame, append(o.data, rhs.data...)), nil
		default:
			if len(o.data)+1 > MaxBytesLen {
				return nil, ErrLimitExceed
			}
			v := byte(in.AsInt64())
			return o.GateKeeper().NewSelectTable(frame, append(o.data, v)), nil
		}
	default:
		return nil, ErrInvalidOperator
	}
}

// LogicalOp performs a logical operation on the SelectTable object using the specified operator and operand, returning an error.
func (o *SelectTable) LogicalOp(_ int, op LogicalOperator, rhsIn IObject) (IObject, error) {
	if rhsIn.Nil() {
		ret, err := logicalOpNil(op)
		return o.GateKeeper().FromBoolError(ret, err)
	}
	return nil, ErrInvalidOperator
}

// UnaryOp applies a unary operation and returns an error indicating an invalid operation.
func (o *SelectTable) UnaryOp(_ int, _ UnaryOperator) (IObject, error) {
	return nil, ErrInvalidOperator
}

// Copy creates and returns a new `SelectTable` object with a duplicated data slice, ensuring no reference sharing.
func (o *SelectTable) Copy(frame int, _ int) IObject {
	return o.GateKeeper().NewSelectTable(frame, append([]byte{}, o.data...))
}

// Falsy determines if the SelectTable object is considered falsy by checking if it contains no data. Returns true if empty.
func (o *SelectTable) Falsy() bool {
	return len(o.data) == 0
}

// Equals checks if the current SelectTable object is equal to another IObject of type *SelectTable, comparing their byte data.
func (o *SelectTable) Equals(x IObject) bool {
	t, ok := x.(*SelectTable)
	if !ok {
		return false
	}
	return bytes.Equal(o.data, t.data)
}

// IndexGet retrieves the data at the specified index from the SelectTable object and returns an error if the index is invalid.
func (o *SelectTable) IndexGet(frame int, index IObject) (IObject, error) {
	intIdx, ok := index.(*Int)
	if !ok {
		return nil, ErrIndexInvalidType
	}
	idxVal := int(intIdx.data)
	if idxVal < 0 || idxVal >= len(o.data) {
		return o.GateKeeper().UndefinedValue(), nil
	}
	return o.GateKeeper().NewInt(frame, int64(o.data[idxVal])), nil
}

// Iterable returns true if the object can be iterated over, otherwise false.
func (o *SelectTable) Iterable() bool {
	return true
}

// Iterate returns an iterator for the SelectTable object, enabling sequential access to its byte data.
func (o *SelectTable) Iterate(frame int) IIterator {
	return o.GateKeeper().NewBytesIterator(frame, o.data, 0)
}

// Count returns the total number of elements in the instance and its sub-elements.
func (o *SelectTable) Count() int {
	return 1
}

// GobEncode serializes the SelectTable's data into a byte slice using gob encoding and returns the result or an error.
func (o *SelectTable) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(o.data); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GobDecode decodes the provided byte slice into the SelectTable's data field using the gob package.
func (o *SelectTable) GobDecode(data []byte) error {
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	if err := decoder.Decode(&o.data); err != nil {
		return err
	}
	return nil
}
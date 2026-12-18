package objects

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
)

const (
	FormatVersion uint32 = 3
)

// Select table encoding layout. The table is a flat byte slice built by the
// compiler and parsed by the OpSelect executor. All offsets are relative to
// the start of the table.
const (
	SelectTableHeaderLen      = 4 // is the size in bytes of the table header: caseCount (uint32, little endian).
	SelectTableCaseLen        = 9 // is the size in bytes of a single case entry.
	SelectCaseIsSendOffset    = 0 // Field offsets within a case entry (relative to the case start).
	SelectCaseIsDefaultOffset = 1
	SelectCaseLocalIdxOffset  = 2
	SelectCaseBodyIpOffset    = 5
)

// BytecodeMetaType represents the constant type name for bytecode metadata objects.
const (
	BytecodeMetaType = "bytecode_meta"
)

// SelectTableLen returns the total byte length of a select table with the
// given number of cases.
func SelectTableLen(caseCount int) int {
	return SelectTableHeaderLen + caseCount*SelectTableCaseLen
}

func init() {
	gob.Register(&BytecodeMeta{})
}

// BytecodeMeta carries the metadata section of a compiled bytecode: the
// bytecode format version, the target sequencer id and the layout
// configuration of the tables the runtime must interpret (currently the
// select table). The VM reads this object at Setup time and rejects
// bytecodes whose format version or sequencer it does not support, so it
// never falls back to compile-time constants.
//
// Instances are created statically by the compiler through the gate keeper
// and travel inside the bytecode metadata container.
type BytecodeMeta struct {
	IAllocator

	// Version is the bytecode format version this bytecode was emitted with.
	Version uint32

	// SequencerId is the id of the sequencer this bytecode targets
	// (see the SequencerId constants in contracts).
	SequencerId string

	// Select table layout configuration (canonical definitions live in
	// contracts/contracts.go).
	SelectHeaderLen   uint32
	SelectCaseLen     uint32
	SelectIsSendOff   uint32
	SelectIsDefOff    uint32
	SelectLocalIdxOff uint32
	SelectBodyIpOff   uint32
}

var _ IObject = (*BytecodeMeta)(nil)

// newBytecodeMeta creates and returns a BytecodeMeta with the layout
// configuration described by the contracts package.
func newBytecodeMeta(allocator IAllocator, version uint32, sequencerId string) *BytecodeMeta {
	return &BytecodeMeta{
		IAllocator:        allocator,
		Version:           version,
		SequencerId:       sequencerId,
		SelectHeaderLen:   uint32(SelectTableHeaderLen),
		SelectCaseLen:     uint32(SelectTableCaseLen),
		SelectIsSendOff:   uint32(SelectCaseIsSendOffset),
		SelectIsDefOff:    uint32(SelectCaseIsDefaultOffset),
		SelectLocalIdxOff: uint32(SelectCaseLocalIdxOffset),
		SelectBodyIpOff:   uint32(SelectCaseBodyIpOffset),
	}
}

// setAllocator sets the allocator for the instance.
func (o *BytecodeMeta) setAllocator(allocator IAllocator) {
	o.IAllocator = allocator
}

// Setup initializes the BytecodeMeta with a specific frame.
func (o *BytecodeMeta) Setup(frame int, version uint32, sequencerId string) {
	o.setFrame(frame)
	o.Version = version
	o.SequencerId = sequencerId
}

// TypeName returns the name of the type as a string, which is "bytecode_meta".
func (o *BytecodeMeta) TypeName() string {
	return BytecodeMetaType
}

// AsInterface converts the object into a generic interface{} type.
func (o *BytecodeMeta) AsInterface() interface{} {
	return o
}

// AsValue attempts to convert the BytecodeMeta object into a reflect.Value.
// Metadata objects have no reflect representation.
func (o *BytecodeMeta) AsValue(target reflect.Type) (reflect.Value, bool) {
	return reflect.Value{}, false
}

// AsBool returns true: a bytecode metadata section is always present.
func (o *BytecodeMeta) AsBool() bool {
	return true
}

// AsInt64 returns the format version as an int64.
func (o *BytecodeMeta) AsInt64() int64 {
	return int64(o.Version)
}

// AsFloat64 returns the format version as a float64.
func (o *BytecodeMeta) AsFloat64() float64 {
	return float64(o.Version)
}

// AsBytes converts the object elements into a single concatenated slice of bytes by calling AsBytes on each field.
func (o *BytecodeMeta) AsBytes() []byte {
	return []byte(o.TypeName())
}

// AsString returns the string representation of the BytecodeMeta object.
func (o *BytecodeMeta) AsString() string {
	return fmt.Sprintf("%s(v=%d)", BytecodeMetaType, o.Version)
}

// AssignValue assigns the data from another `BytecodeMeta` object to the
// current instance, returning an error if the types are incompatible.
func (o *BytecodeMeta) AssignValue(v IObject) error {
	target, ok := v.(*BytecodeMeta)
	if !ok {
		return ErrNotAssignable
	}
	o.Version = target.Version
	o.SelectHeaderLen = target.SelectHeaderLen
	o.SelectCaseLen = target.SelectCaseLen
	o.SelectIsSendOff = target.SelectIsSendOff
	o.SelectIsDefOff = target.SelectIsDefOff
	o.SelectLocalIdxOff = target.SelectLocalIdxOff
	o.SelectBodyIpOff = target.SelectBodyIpOff
	return nil
}

// Nil checks if the object is nil and always returns false.
func (o *BytecodeMeta) Nil() bool {
	return false
}

// IndexSet always returns ErrIndexUnsupported, as metadata objects are not indexable.
func (o *BytecodeMeta) IndexSet(_, _ IObject) (err error) {
	return ErrIndexUnsupported
}

// Call always returns an error: metadata objects are not callable.
func (o *BytecodeMeta) Call(_ int, _ ...IObject) (retCount uint, ret IObject, err error) {
	return 0, nil, fmt.Errorf("bytecode metadata object is not callable")
}

// Length returns the number of metadata fields carried by the object.
func (o *BytecodeMeta) Length() int {
	return 7
}

// ArithmeticOp performs an arithmetic operation on the BytecodeMeta object.
// Arithmetic on metadata is not supported.
func (o *BytecodeMeta) ArithmeticOp(frame int, op ArithmeticOperator, in IObject) (IObject, error) {
	return nil, ErrInvalidOperator
}

// LogicalOp performs a logical operation on the BytecodeMeta object.
// Logical operations on metadata are not supported.
func (o *BytecodeMeta) LogicalOp(_ int, op LogicalOperator, rhsIn IObject) (IObject, error) {
	return nil, ErrInvalidOperator
}

// UnaryOp applies a unary operation and returns an error indicating an invalid operation.
func (o *BytecodeMeta) UnaryOp(_ int, _ UnaryOperator) (IObject, error) {
	return nil, ErrInvalidOperator
}

// Copy creates and returns a new `BytecodeMeta` object with the same field values.
func (o *BytecodeMeta) Copy(frame int, _ int) IObject {
	cp := newBytecodeMeta(NewAllocator(o.GateKeeper(), frame), o.Version, o.SequencerId)
	cp.SelectHeaderLen = o.SelectHeaderLen
	cp.SelectCaseLen = o.SelectCaseLen
	cp.SelectIsSendOff = o.SelectIsSendOff
	cp.SelectIsDefOff = o.SelectIsDefOff
	cp.SelectLocalIdxOff = o.SelectLocalIdxOff
	cp.SelectBodyIpOff = o.SelectBodyIpOff
	return cp
}

// Falsy returns false: a bytecode metadata object is never falsy.
func (o *BytecodeMeta) Falsy() bool {
	return false
}

// Equals checks if the current BytecodeMeta object is equal to another
// IObject of type *BytecodeMeta, comparing all fields.
func (o *BytecodeMeta) Equals(x IObject) bool {
	t, ok := x.(*BytecodeMeta)
	if !ok {
		return false
	}
	return o.Version == t.Version &&
		o.SelectHeaderLen == t.SelectHeaderLen &&
		o.SelectCaseLen == t.SelectCaseLen &&
		o.SelectIsSendOff == t.SelectIsSendOff &&
		o.SelectIsDefOff == t.SelectIsDefOff &&
		o.SelectLocalIdxOff == t.SelectLocalIdxOff &&
		o.SelectBodyIpOff == t.SelectBodyIpOff
}

// IndexGet retrieves a metadata field by index. Index 0 is the format
// version, indices 1-6 are the select table layout fields.
func (o *BytecodeMeta) IndexGet(frame int, index IObject) (IObject, error) {
	intIdx, ok := index.(*Int)
	if !ok {
		return nil, ErrIndexInvalidType
	}
	idxVal := int(intIdx.data)
	switch {
	case idxVal == 0:
		return o.GateKeeper().NewInt(frame, int64(o.Version)), nil
	case idxVal == 1:
		return o.GateKeeper().NewInt(frame, int64(o.SelectHeaderLen)), nil
	case idxVal == 2:
		return o.GateKeeper().NewInt(frame, int64(o.SelectCaseLen)), nil
	case idxVal == 3:
		return o.GateKeeper().NewInt(frame, int64(o.SelectIsSendOff)), nil
	case idxVal == 4:
		return o.GateKeeper().NewInt(frame, int64(o.SelectIsDefOff)), nil
	case idxVal == 5:
		return o.GateKeeper().NewInt(frame, int64(o.SelectLocalIdxOff)), nil
	case idxVal == 6:
		return o.GateKeeper().NewInt(frame, int64(o.SelectBodyIpOff)), nil
	default:
		return o.GateKeeper().UndefinedValue(), nil
	}
}

// Iterable returns false: metadata objects are not iterated over.
func (o *BytecodeMeta) Iterable() bool {
	return false
}

// Iterate returns nil, as metadata objects are not iterable.
func (o *BytecodeMeta) Iterate(frame int) IIterator {
	return nil
}

// Count returns the total number of elements in the instance.
func (o *BytecodeMeta) Count() int {
	return 1
}

// GobEncode serializes the BytecodeMeta fields into a byte slice using gob encoding.
func (o *BytecodeMeta) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(o.Version); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SequencerId); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SelectHeaderLen); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SelectCaseLen); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SelectIsSendOff); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SelectIsDefOff); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SelectLocalIdxOff); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.SelectBodyIpOff); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GobDecode decodes the provided byte slice into the BytecodeMeta fields using the gob package.
func (o *BytecodeMeta) GobDecode(data []byte) error {
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	if err := decoder.Decode(&o.Version); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SequencerId); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SelectHeaderLen); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SelectCaseLen); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SelectIsSendOff); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SelectIsDefOff); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SelectLocalIdxOff); err != nil {
		return err
	}
	if err := decoder.Decode(&o.SelectBodyIpOff); err != nil {
		return err
	}
	return nil
}

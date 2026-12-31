package objects

import (
	"bytes"
	"encoding/gob"
	"fmt"
	"reflect"
	"sort"
	"strings"
)

func init() {
	gob.Register(&Struct{})
}

// Struct is a composite object that implements the IObject interface and stores a collection of key-Code pairs.
type Struct struct {
	IAllocator
	typeName string
	data     map[string]IObject
	hasCells bool // some field is a cell (its address was taken, see FieldAddress)
}

// NewStruct creates a new instance of MapImmutable with the provided map of string keys and IObject Code.
func newStruct(allocator IAllocator, value map[string]IObject) IObject {
	if len(value) > MaxStructLen {
		nv := make(map[string]IObject)
		for k, v := range value {
			if len(nv) > MaxStructLen {
				break
			}
			nv[k] = v
		}
		value = nv
	}
	return &Struct{
		IAllocator: allocator,
		typeName:   "",
		data:       value,
	}
}

// setAllocator sets the allocator for the instance, defining its memory management and lifecycle behavior.
func (o *Struct) setAllocator(allocator IAllocator) {
	o.IAllocator = allocator
}

// Setup initializes the Struct instance with the given frame, type name, and a map of key-IObject pairs.
func (o *Struct) Setup(frame int, typeName string, v map[string]IObject) {
	o.setFrame(frame)
	o.typeName = typeName
	if len(v) > MaxStructLen {
		// todo truncate struct
	}
	o.data = v
	o.hasCells = false
}

// view returns the fields with their values: the data itself unless some field
// is a cell, in which case a resolved copy (readers only).
func (o *Struct) view() map[string]IObject {
	if !o.hasCells {
		return o.data
	}
	m := make(map[string]IObject, len(o.data))
	for k, v := range o.data {
		m[k] = fieldValue(v)
	}
	return m
}

// FieldAddress returns the address of a field (&s.f): the field becomes a cell,
// shared by the struct and the pointer, so writes through either are seen by both.
func (o *Struct) FieldAddress(key string) IObject {
	v, ok := o.data[key]
	if !ok {
		v = o.GateKeeper().UndefinedValue()
	}
	if cell, isCell := v.(*ObjectPointer); isCell && cell.fieldCell {
		return cell
	}
	cell := o.GateKeeper().NewObjectPointer(o.Frame(), &v).(*ObjectPointer)
	cell.fieldCell = true
	cell.AddRef() // owned by the struct
	o.data[key] = cell
	o.hasCells = true
	return cell
}

// AsInterface converts the object into a generic interface{} type and returns the underlying data.
func (o *Struct) AsInterface() interface{} {
	res := make(map[string]interface{})
	for key, v := range o.view() {
		res[key] = v.AsInterface()
	}
	return res
}

// AsValue attempts to convert the Struct's internal data to a reflect.Value of the specified map type. Returns success status.
func (o *Struct) AsValue(target reflect.Type) (reflect.Value, bool) {
	return _reflectMap(o.view(), target)
}

// AsBool converts the Struct to a boolean, returning true if the Struct contains at least one key-Code pair; otherwise false.
func (o *Struct) AsBool() bool {
	return len(o.data) > 0
}

// AsInt64 returns the len of the array as an int64 Code.
func (o *Struct) AsInt64() int64 {
	return int64(len(o.data))
}

// AsFloat64 returns the len of the array as an int64 Code.
func (o *Struct) AsFloat64() float64 {
	return float64(len(o.data))
}

// AsBytes converts the object elements into a single concatenated slice of bytes by calling AsBytes on each element.
func (o *Struct) AsBytes() []byte {
	var res []byte
	for _, v := range o.view() {
		res = append(res, v.AsBytes()...)
	}
	return res
}

// AsString returns a string representation of the Struct object, formatting its key-Code pairs into a map-like structure.
func (o *Struct) AsString() string {
	var pairs []string
	for k, v := range o.view() {
		pairs = append(pairs, fmt.Sprintf("%s: %s", k, v.AsString()))
	}
	// in a fixed order: the string is also the key of a struct in a map
	sort.Strings(pairs)
	return fmt.Sprintf("{%s}", strings.Join(pairs, ", "))
}

// AssignValue assigns the elements of another Struct to the current Struct if the input is of type *Struct, otherwise returns an error.
func (o *Struct) AssignValue(v IObject) error {
	switch v := v.(type) {
	case *Struct:
		o.data = v.data
		o.hasCells = v.hasCells
		return nil
	case *Map:
		o.data = v.data
	default:
		return ErrNotAssignable
	}
	return nil
}

// Nil checks if the object is nil and always returns false.
func (o *Struct) Nil() bool {
	return false
}

// LogicalOp performs a logical operation using the specified operator and operand, returning the result or an error.
func (o *Struct) LogicalOp(_ int, op LogicalOperator, rhsIn IObject) (IObject, error) {
	if rhsIn.Nil() {
		ret, err := logicalOpNil(op)
		return o.GateKeeper().FromBoolError(ret, err)
	}
	// Go struct comparison: equal when all fields are equal.
	if rhs, ok := rhsIn.(*Struct); ok {
		switch op {
		case OperatorLogicalEq:
			return o.GateKeeper().FromBoolError(o.Equals(rhs), nil)
		case OperatorLogicalNotEq:
			return o.GateKeeper().FromBoolError(!o.Equals(rhs), nil)
		}
	}
	return nil, ErrInvalidOperator
}

// ArithmeticOp performs an arithmetic operation using the given operator and operand, returning the result or an error.
func (o *Struct) ArithmeticOp(_ int, _ ArithmeticOperator, _ IObject) (IObject, error) {
	return nil, ErrInvalidOperator
}

// UnaryOp performs a unary operation on the Struct object and always returns ErrInvalidOperator.
func (o *Struct) UnaryOp(_ int, _ UnaryOperator) (IObject, error) {
	return nil, ErrInvalidOperator
}

// Call invokes the Object with the provided arguments, returning a result object and an error, if any.
func (o *Struct) Call(_ int, _ ...IObject) (retCount uint, ret IObject, err error) {
	return 0, nil, nil
}

// ForEach iterates over all key-value pairs in the Struct's data, applying the provided function to each pair.
func (o *Struct) ForEach(fn func(key string, obj IObject)) {
	for k, v := range o.view() {
		fn(k, v)
	}
}

// Length returns the number of key-Code pairs stored in the Struct.
func (o *Struct) Length() int {
	return len(o.data)
}

// TypeName returns the type name of the object as a string.
func (o *Struct) TypeName() string {
	return o.typeName
}

// Copy creates and returns a new IObject by duplicating the internal state of the Struct instance.
func (o *Struct) Copy(frame int, depth int) IObject {
	c := make(map[string]IObject)
	for k, v := range o.view() {
		if depth >= MaxDepth {
			break
		}
		c[k] = v.Copy(frame, depth+1)
	}
	return o.GateKeeper().NewStruct(frame, o.typeName, c)
}

// ValueCopy returns a copy with Go value semantics, the copy made by an assignment
// or by passing a struct by value: a new set of fields, struct-typed fields copied
// recursively, everything else (slices, maps, pointers, channels, funcs) shared.
// Shared fields gain a reference: releasing the copy must not recycle them while
// the original still holds them.
func (o *Struct) ValueCopy(frame int) IObject {
	c := make(map[string]IObject, len(o.data))
	for k, v := range o.data {
		c[k] = ValueCopyOf(frame, fieldValue(v))
	}
	return o.GateKeeper().NewStruct(frame, o.typeName, c)
}

// fieldValue returns the value of a struct field entry: the content of the cell
// for a field whose address has been taken (see FieldAddress), the entry itself otherwise.
func fieldValue(v IObject) IObject {
	if cell, ok := v.(*ObjectPointer); ok && cell.fieldCell {
		return *cell.data
	}
	return v
}

// Falsy returns true if the Struct contains no Code, otherwise false.
func (o *Struct) Falsy() bool {
	return len(o.data) == 0
}

// IndexGet retrieves the Code associated with the given index within the Struct. Returns an error for invalid index types.
func (o *Struct) IndexGet(_ int, index IObject) (IObject, error) {
	strIdx := index.AsString()
	res, ok := o.data[strIdx]
	if !ok {
		res = o.GateKeeper().UndefinedValue()
	}
	if o.hasCells {
		res = fieldValue(res)
	}
	return res, nil
}

// IndexSet updates or assigns a Code to the specified index within the Struct. Returns an error for invalid index types.
func (o *Struct) IndexSet(index, value IObject) error {
	strIdx := index.AsString()
	if v, ok := o.data[strIdx]; ok {
		if cell, isCell := v.(*ObjectPointer); isCell && cell.fieldCell {
			// the field is shared with a pointer: write into the cell
			o.GateKeeper().SetPointer(cell, value)
			return nil
		}
		v.ReleaseRef()
	}
	value.AddRef()
	o.data[strIdx] = value
	return nil
}

// Equals checks if the current Struct is equal to another IObject by comparing their key-Code pairs and lengths.
func (o *Struct) Equals(in IObject) bool {
	switch x := in.(type) {
	case *Struct:
		if len(o.data) != len(x.data) {
			return false
		}
		other := x.view()
		for k, v := range o.view() {
			tv := other[k]
			if !v.Equals(tv) {
				return false
			}
		}
		return true
	default:
		return false
	}
}

// Iterate returns an IIterator for traversing the key-Code pairs in the Struct's internal map.
func (o *Struct) Iterate(frame int) IIterator {
	return o.GateKeeper().NewStructIterator(frame, o.view(), 0)
}

// Iterable checks if the object can be iterated over. Always returns true for this implementation.
func (o *Struct) Iterable() bool {
	return true
}

// Count returns the total number of elements in the instance and its sub-elements.
func (o *Struct) Count() int {
	counter := 0
	for _, v := range o.view() {
		counter += v.Count()
	}
	return counter
}

// GobEncode serializes the Struct's data into a byte slice using gob encoding and returns the result or an error.
func (o *Struct) GobEncode() ([]byte, error) {
	var buf bytes.Buffer
	encoder := gob.NewEncoder(&buf)
	if err := encoder.Encode(o.typeName); err != nil {
		return nil, err
	}
	if err := encoder.Encode(o.view()); err != nil {
		return nil, err
	}
	return buf.Bytes(), nil
}

// GobDecode decodes the provided byte slice into the Struct's data field using the gob package.
func (o *Struct) GobDecode(data []byte) error {
	buf := bytes.NewBuffer(data)
	decoder := gob.NewDecoder(buf)
	if err := decoder.Decode(&o.typeName); err != nil {
		return err
	}
	if err := decoder.Decode(&o.data); err != nil {
		return err
	}
	return nil
}

package objects

import (
	"errors"
	"fmt"
	"math"
)

// Go numeric types.
//
// An Int holds every integer as an int64 and its Go type (IntKind): the
// results of the operations on it are reduced to the width of the type, as Go
// does (int8(127)+1 == -128, uint8(0)-1 == 255); a uint64 holds its bits, and
// its division, remainder, right shift, comparison and printing are unsigned.
// An untyped constant (an Int of IntKindInt) combined with a typed operand
// takes its type. A Float may be a float32 (single), rounded after each
// operation. Conversions, T(x), are made by OpConvert (see ConvertNumeric).

// IntKind is the Go type of an integer value.
type IntKind uint8

const (
	IntKindInt IntKind = iota // int, int64 (and untyped integer constants)
	IntKindInt8
	IntKindInt16
	IntKindInt32 // int32, rune
	IntKindUint8 // uint8, byte
	IntKindUint16
	IntKindUint32
	IntKindUint64 // uint64, uint, uintptr
)

// Conversion targets of OpConvert besides the integer kinds.
const (
	ConvertFloat64 = 8
	ConvertFloat32 = 9
)

// ErrNegativeShift is returned for a shift by a negative count.
var ErrNegativeShift = errors.New("negative shift amount")

const minInt64 = math.MinInt64

// NumericKinds maps the Go numeric type names to their OpConvert target.
var NumericKinds = map[string]uint8{
	"int": uint8(IntKindInt), "int64": uint8(IntKindInt),
	"int8": uint8(IntKindInt8), "int16": uint8(IntKindInt16), "int32": uint8(IntKindInt32), "rune": uint8(IntKindInt32),
	"uint8": uint8(IntKindUint8), "byte": uint8(IntKindUint8), "uint16": uint8(IntKindUint16), "uint32": uint8(IntKindUint32),
	"uint64": uint8(IntKindUint64), "uint": uint8(IntKindUint64), "uintptr": uint8(IntKindUint64),
	"float64": ConvertFloat64, "float32": ConvertFloat32,
}

// wrapInt reduces v to the width of kind.
func wrapInt(v int64, kind IntKind) int64 {
	switch kind {
	case IntKindInt8:
		return int64(int8(v))
	case IntKindInt16:
		return int64(int16(v))
	case IntKindInt32:
		return int64(int32(v))
	case IntKindUint8:
		return int64(uint8(v))
	case IntKindUint16:
		return int64(uint16(v))
	case IntKindUint32:
		return int64(uint32(v))
	}
	return v
}

// NewIntKind returns an Int of the given kind holding v reduced to its width.
func NewIntKind(gk IGateKeeper, frame int, v int64, kind IntKind) IObject {
	obj := gk.NewInt(frame, wrapInt(v, kind))
	if kind != IntKindInt {
		obj.(*Int).kind = kind
	}
	return obj
}

// NewFloatKind returns a Float holding v, a float32 when single.
func NewFloatKind(gk IGateKeeper, frame int, v float64, single bool) IObject {
	if single {
		v = float64(float32(v))
	}
	obj := gk.NewFloat(frame, v)
	if single {
		obj.(*Float).single = true
	}
	return obj
}

// floatResult computes lhs op rhs on floats (an untyped integer constant with
// a float operand).
func floatResult(gk IGateKeeper, frame int, lhs float64, op ArithmeticOperator, rhs float64, single bool) (IObject, error) {
	ret, err := arithmeticOpFloat64(lhs, op, rhs)
	if err != nil {
		return nil, err
	}
	return NewFloatKind(gk, frame, ret, single), nil
}

// arithmeticOpUint64 computes lhs op rhs on uint64 values, returning the bits.
func arithmeticOpUint64(lhs uint64, op ArithmeticOperator, rhs uint64) (int64, error) {
	switch op {
	case OperatorQuo:
		if rhs == 0 {
			return -1, ErrDivisionByZero
		}
		return int64(lhs / rhs), nil
	case OperatorRem:
		if rhs == 0 {
			return -1, ErrDivisionByZero
		}
		return int64(lhs % rhs), nil
	case OperatorShr:
		return int64(lhs >> rhs), nil
	case OperatorShl:
		return int64(lhs << rhs), nil
	}
	return arithmeticOpInt64(int64(lhs), op, int64(rhs))
}

// ConvertNumeric converts v to the numeric type target (an IntKind,
// ConvertFloat64 or ConvertFloat32), as Go's T(v).
func ConvertNumeric(gk IGateKeeper, frame int, v IObject, target uint8) (IObject, error) {
	if target == ConvertFloat64 || target == ConvertFloat32 {
		single := target == ConvertFloat32
		var f float64
		switch x := v.(type) {
		case *Float:
			if x.single == single {
				return x, nil
			}
			f = x.data
		case *Int:
			f = x.AsFloat64()
		case *Char:
			f = float64(x.data)
		default:
			return nil, fmt.Errorf("cannot convert %s to a float", v.TypeName())
		}
		return NewFloatKind(gk, frame, f, single), nil
	}
	kind := IntKind(target)
	var n int64
	switch x := v.(type) {
	case *Int:
		if x.kind == kind {
			return x, nil
		}
		n = x.data
	case *Float:
		if kind == IntKindUint64 && x.data >= 1<<63 {
			n = int64(uint64(x.data))
		} else {
			n = int64(x.data)
		}
	case *Char:
		n = int64(x.data)
	default:
		return nil, fmt.Errorf("cannot convert %s to an integer", v.TypeName())
	}
	return NewIntKind(gk, frame, n, kind), nil
}

// HasType reports whether v is of the type named name, as a type assertion or
// a type switch checks it: an integer or a float of the given Go type, or an
// object of that type name.
func HasType(v IObject, name string) bool {
	switch x := v.(type) {
	case *Int:
		if target, ok := NumericKinds[name]; ok && target <= uint8(IntKindUint64) {
			return IntKind(target) == x.kind
		}
	case *Float:
		switch name {
		case "float64":
			return !x.single
		case "float32":
			return x.single
		}
	}
	return v.TypeName() == name
}

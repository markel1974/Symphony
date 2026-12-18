package objects

import (
	"errors"
	"fmt"
)

var (
	// ErrDivisionByZero indicates an error caused by an attempt to divide a numeric Code by zero.
	ErrDivisionByZero = errors.New("division by zero")

	// ErrStackOverflow is returned when the execution stack exceeds its allowed limit, indicating a stack overflow condition.
	ErrStackOverflow = errors.New("stack overflow")

	// ErrSelectorNotProvided indicates that no selector was provided for an operation requiring at least one selector.
	ErrSelectorNotProvided = errors.New("selector not provided")

	// ErrUnimplemented indicates that the requested functionality has not been implemented.
	ErrUnimplemented = errors.New("unimplemented")

	// ErrInvalidOperator represents an error returned when an unsupported or invalid operator is encountered.
	ErrInvalidOperator = errors.New("invalid operator")

	// ErrNotAssignable is used to indicate an error when attempting to assign an incompatible or unsupported Code.
	ErrNotAssignable = errors.New("not assignable")

	// ErrInvalidArgumentsNumber indicates that the number of arguments provided is invalid for the operation or function.
	ErrInvalidArgumentsNumber = errors.New("invalid arguments number")

	// ErrLimitExceed is returned when an operation exceeds a predefined limit, such as maximum len or capacity.
	ErrLimitExceed = errors.New("limit exceed")

	// ErrNotIterator is returned when an operation is attempted on an object that is not an iterator.
	ErrNotIterator = errors.New("not an iterator")

	// ErrNotIterable is returned when an operation is attempted on an object that is not iterable.
	ErrNotIterable = errors.New("not iterable")

	// ErrIndexOutOfBounds indicates an error where an index is out of the allowable range for an operation.
	ErrIndexOutOfBounds = errors.New("index out of bounds")

	// ErrIndexInvalidType represents an error occurring when an index is of an invalid or unsupported type for the given operation.
	ErrIndexInvalidType = errors.New("invalid index type")

	// ErrIndexNotIndexable represents an error indicating that an object is not indexable.
	ErrIndexNotIndexable = errors.New("not indexable")

	// ErrIndexUnsupported indicates that an index operation is unsupported for the given object.
	ErrIndexUnsupported = errors.New("unsupported index")

	// ErrIndexInvalidValueType represents an error occurring when an index operation involves an invalid index Code type.
	ErrIndexInvalidValueType = errors.New("invalid index Code type")

	// ErrCloseNilChannel is returned when attempting to close a nil channel.
	// It mirrors the Go runtime panic "close of nil channel" and should be
	// surfaced to the Symphony code as a panic.
	ErrCloseNilChannel = errors.New("close of nil channel")

	// ErrCloseClosedChannel is returned when attempting to close a channel that
	// has already been closed. It mirrors the Go runtime panic "close of closed
	// channel" and should be surfaced to the Symphony code as a panic.
	ErrCloseClosedChannel = errors.New("close of closed channel")

	// ErrSendOnClosedChannel is returned when attempting to send on a closed
	// channel. It mirrors the Go runtime panic "send on closed channel".
	ErrSendOnClosedChannel = errors.New("send on closed channel")
)

// NewInvalidArgumentError creates and returns an error indicating that an argument has an invalid type.
func NewInvalidArgumentError(index int, expected string, found string) error {
	name := fmt.Sprintf("argument %d", index)
	return fmt.Errorf("invalid type for argument '%s': expected %s, found %s", name, expected, found)
}

// ComputeIndexGetError converts indexing-related errors into descriptive error messages for non-indexable or invalid types.
func ComputeIndexGetError(err error, dst string, sel string) error {
	if errors.Is(err, ErrIndexNotIndexable) {
		return fmt.Errorf("not indexable: %s", dst)
	}
	if errors.Is(err, ErrIndexInvalidType) {
		return fmt.Errorf("invalid index type: %s", sel)
	}
	return err
}

// ComputeIndexSetError transforms specific index operation errors into user-friendly error messages.
// Returns an error indicating why the index operation failed based on the type of the given error.
func ComputeIndexSetError(err error, dst string, src string) error {
	if errors.Is(err, ErrIndexUnsupported) {
		return fmt.Errorf("not index-assignable: %s", dst)
	}
	if errors.Is(err, ErrIndexInvalidValueType) {
		return fmt.Errorf("invaid index Code type: %s", src)
	}
	return err
}

// ComputeIteratorError returns a formatted error if the provided error matches ErrNotIterator, otherwise returns the original error.
func ComputeIteratorError(err error, typeName string) error {
	if errors.Is(err, ErrNotIterator) {
		return fmt.Errorf("not an iterator: %s", typeName)
	}
	if errors.Is(err, ErrNotIterable) {
		return fmt.Errorf("not iterable: %s", typeName)
	}
	return err
}

// ComputeCallError checks if the provided error matches ErrInvalidArgumentsNumber and returns a descriptive error, if so.
func ComputeCallError(err error, fn string) error {
	if errors.Is(err, ErrInvalidArgumentsNumber) {
		return fmt.Errorf("wrong number of arguments in call to '%s'", fn)
	}
	return err
}

// PanicError represents a panic triggered by the Symphony code.
// It wraps the panic value and allows the VM to distinguish panics from system errors.
type PanicError struct {
	Value IObject
}

// Error returns the string representation of the panic value.
func (e *PanicError) Error() string {
	if e.Value == nil {
		return "panic"
	}
	return e.Value.AsString()
}

// NewPanicError creates a new PanicError with the given value.
func NewPanicError(value IObject) *PanicError {
	return &PanicError{Value: value}
}

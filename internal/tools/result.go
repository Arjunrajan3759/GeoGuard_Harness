// Package tools provides the tool-result foundation; dispatch arrives in Phase 7.
package tools

import "github.com/Arjunrajan3759/GeoGuard_Harness/internal/gerr"

// Result holds a typed command only for successful calls. Its zero value has no command.
// C will be the backend command type once Phase 6 implements that adapter.
// Fields are private so callers cannot attach a command to a failed result.
type Result[C any] struct {
	status  gerr.Status
	command *C
	failure *gerr.Error
}

// OK constructs a successful result, optionally carrying a command by value.
func OK[C any](command *C) Result[C] {
	if command == nil {
		return Result[C]{status: gerr.StatusOK}
	}
	copyCommand := *command
	return Result[C]{status: gerr.StatusOK, command: &copyCommand}
}

// Failed constructs an error result without a command.
func Failed[C any](failure *gerr.Error) Result[C] {
	return Result[C]{status: gerr.StatusError, failure: validFailure(failure)}
}

// Rejected constructs a rejected result without a command.
func Rejected[C any](failure *gerr.Error) Result[C] {
	return Result[C]{status: gerr.StatusRejected, failure: validFailure(failure)}
}

func validFailure(failure *gerr.Error) *gerr.Error {
	if failure == nil {
		return &gerr.Error{Code: gerr.InternalError, Message: "missing failure reason; try supplying a structured error"}
	}
	return failure
}

// Status returns the outcome; an uninitialized result fails closed.
func (r Result[C]) Status() gerr.Status {
	if r.status == "" {
		return gerr.StatusError
	}
	return r.status
}

// Command returns a copy of the command, or nil for unsuccessful calls.
func (r Result[C]) Command() *C {
	if r.Status() != gerr.StatusOK || r.command == nil {
		return nil
	}
	command := *r.command
	return &command
}

// Failure returns the diagnostic error, if supplied.
func (r Result[C]) Failure() *gerr.Error { return r.failure }

// HasCommand reports whether a successful result carries a command.
func HasCommand[C any](result Result[C]) bool {
	return result.Status() == gerr.StatusOK && result.command != nil
}

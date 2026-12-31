// Package zerr provides errors carrying a severity level, an optional numeric
// code and an optional wrapped cause.
//
// A [ZError] has its own severity and code: they are not inherited from the
// error it wraps, and [IsSeverity], [GetCode] and [GetMessage] only look at the
// first ZError of a chain.
package zerr

import (
	"errors"
	"fmt"
	"strings"
)

// ZError the enhanced error structure.
type ZError struct {
	severity       Severity
	code           int64
	message        string
	err            error
	causeInMessage bool
}

// Error returns the severity, the code if it is not zero, the message and the
// text of the wrapped error.
func (z *ZError) Error() string {
	var buf strings.Builder

	buf.WriteString(z.severity.String())
	if z.code != 0 {
		fmt.Fprintf(&buf, "[%d]", z.code)
	}
	buf.WriteString(" - ")
	buf.WriteString(z.message)
	if z.err != nil && !z.causeInMessage {
		buf.WriteString(": ")
		buf.WriteString(z.err.Error())
	}
	return buf.String()
}

// Severity returns the severity of the error.
func (z *ZError) Severity() Severity {
	return z.severity
}

// Code returns the code of the error, zero meaning no code.
func (z *ZError) Code() int64 {
	return z.code
}

// Message returns the message of the error. For an error created by [Errorf]
// and its variants, it includes the text of the errors formatted with %w.
func (z *ZError) Message() string {
	return z.message
}

// Unwrap returns the wrapped error, or nil if there is none.
func (z *ZError) Unwrap() error {
	return z.err
}

// New returns an error with the [Error] severity.
func New(message string) error {
	return &ZError{
		severity: Error,
		code:     0,
		message:  message,
	}
}

// NewS returns an error with the given severity.
func NewS(severity Severity, message string) error {
	return &ZError{
		severity: severity,
		code:     0,
		message:  message,
	}
}

// NewC returns an error with the [Error] severity and the given code.
func NewC(code int64, message string) error {
	return &ZError{
		severity: Error,
		code:     code,
		message:  message,
	}
}

// NewSC returns an error with the given severity and code.
func NewSC(severity Severity, code int64, message string) error {
	return &ZError{
		severity: severity,
		code:     code,
		message:  message,
	}
}

// Errorf is like [New] with a message formatted as by [fmt.Errorf], including
// the %w verb.
func Errorf(format string, v ...any) error {
	return newf(Error, 0, format, v...)
}

// ErrorSf is like [Errorf] with the given severity.
func ErrorSf(severity Severity, format string, v ...any) error {
	return newf(severity, 0, format, v...)
}

// ErrorCf is like [Errorf] with the given code.
func ErrorCf(code int64, format string, v ...any) error {
	return newf(Error, code, format, v...)
}

// ErrorSCf is like [Errorf] with the given severity and code.
func ErrorSCf(severity Severity, code int64, format string, v ...any) error {
	return newf(severity, code, format, v...)
}

// newf builds the errors of the Errorf family.
func newf(severity Severity, code int64, format string, v ...any) error {
	formatted := fmt.Errorf(format, v...)

	// With several %w, keep the fmt error itself: it is the one that gives
	// errors.Is and errors.As access to all the causes.
	cause := errors.Unwrap(formatted)
	if _, ok := formatted.(interface{ Unwrap() []error }); ok {
		cause = formatted
	}

	return &ZError{
		severity:       severity,
		code:           code,
		message:        formatted.Error(),
		err:            cause,
		causeInMessage: true,
	}
}

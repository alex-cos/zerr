package zerr

// Wrap returns an error with the [Error] severity and no code, wrapping err.
// The severity and code of err are not inherited.
//
// The result is not nil even if err is nil: check err before wrapping it.
func Wrap(err error, message string) error {
	return &ZError{
		severity: Error,
		code:     0,
		message:  message,
		err:      err,
	}
}

// WrapS is like [Wrap] with the given severity.
func WrapS(severity Severity, err error, message string) error {
	return &ZError{
		severity: severity,
		code:     0,
		message:  message,
		err:      err,
	}
}

// WrapC is like [Wrap] with the given code.
func WrapC(code int64, err error, message string) error {
	return &ZError{
		severity: Error,
		code:     code,
		message:  message,
		err:      err,
	}
}

// WrapSC is like [Wrap] with the given severity and code.
func WrapSC(severity Severity, code int64, err error, message string) error {
	return &ZError{
		severity: severity,
		code:     code,
		message:  message,
		err:      err,
	}
}

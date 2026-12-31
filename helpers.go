package zerr

import "errors"

// IsSeverity reports whether the first [ZError] in the chain of err has the
// given severity. The errors it wraps are not examined.
func IsSeverity(err error, severity Severity) bool {
	var zerr *ZError
	if errors.As(err, &zerr) {
		return zerr.severity == severity
	}
	return false
}

// GetCode returns the code of the first [ZError] in the chain of err, which is
// zero if it has no code. The boolean is false if the chain has no ZError.
func GetCode(err error) (int64, bool) {
	var zerr *ZError
	if errors.As(err, &zerr) {
		return zerr.code, true
	}
	return 0, false
}

// GetMessage returns the message of the first [ZError] in the chain of err,
// without the text added by the errors wrapping it. If the chain has no ZError,
// it returns err.Error(), or an empty string if err is nil.
func GetMessage(err error) string {
	var zerr *ZError
	if err == nil {
		return ""
	}
	if errors.As(err, &zerr) {
		return zerr.message
	}
	return err.Error()
}

// Chain returns err followed by the errors it wraps, from outer to inner. It
// stops at an error wrapping several errors, such as the result of
// [errors.Join]. It returns nil if err is nil.
func Chain(err error) []error {
	if err == nil {
		return nil
	}
	chain := []error{err}
	for {
		u, ok := err.(interface{ Unwrap() error })
		if !ok {
			break
		}
		next := u.Unwrap()
		if next == nil {
			break
		}
		chain = append(chain, next)
		err = next
	}
	return chain
}

package errors

import "errors"

// Error is a domain error carrying a stable code that is surfaced to GraphQL
// clients under extensions.code.
type Error struct {
	Code    string
	Message string
}

func (e *Error) Error() string {
	return e.Message
}

var (
	// ErrKeyNotFound is returned when a key does not exist.
	ErrKeyNotFound = &Error{Code: "KEY_NOT_FOUND_EXCEPTION", Message: "key not found"}
	// ErrOperationNotPermitted is returned when a request fails the security
	// rule guarding an operation.
	ErrOperationNotPermitted = &Error{Code: "OPERATION_NOT_PERMITTED", Message: "you do not have access to perform this operation"}
	// ErrInternal stands in for any other failure, such as a database error,
	// so that hosts, SQL and driver details are logged rather than returned
	// to clients.
	ErrInternal = &Error{Code: "INTERNAL_SERVER_ERROR", Message: "internal server error"}
)

// CodeOf returns the code of the first domain error in err's chain, and
// whether one was found.
func CodeOf(err error) (string, bool) {
	var domainErr *Error
	if errors.As(err, &domainErr) {
		return domainErr.Code, true
	}

	return "", false
}

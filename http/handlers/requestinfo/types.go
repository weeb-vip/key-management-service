package requestinfo

import "net/http"

const (
	UserTypeGuest UserType = "GUEST"
	UserTypeUser  UserType = "USER"
)

type RequestInfo struct {
	UserID    *string
	Purpose   *string
	RawToken  *string
	UserType  *UserType
	RemoteIP  *string
	UserAgent *string
	// Headers carries the raw request headers, which the @protected directive
	// checks against the configured security rules.
	Headers http.Header
}

type UserType string

func (e UserType) IsValid() bool {
	switch e {
	case UserTypeUser, UserTypeGuest:
		return true
	}

	return false
}

func (e UserType) String() string {
	return string(e)
}

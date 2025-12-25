package errlst

import "errors"

// list of errors.
var (
	// ErrBadRequest is used when occurs bad request.
	ErrBadRequest = errors.New("bad request")

	// ErrInvalidCredentials is used when occurs invalid credentials.
	ErrInvalidCredentials = errors.New("invalid credentials")

	// ErrInternalServerError is used when occurs internal server error.
	ErrInternalServerError = errors.New("internal server error")

	// ErrConflict is used when occurs conflict in app.
	ErrConflict = errors.New("conflict")

	// ErrNotFound is not found error.
	ErrNotFound = errors.New("not found")

	// ErrUnauthorized error is used when occurs unauthorized error.
	ErrUnauthorized = errors.New("unauthorized")

	// ErrForbidden error is used occurs when we find forbidden error.
	ErrForbidden = errors.New("permission denied")

	// ErrUnprocessableEntity error is used occurs when we find unprocessable entity error.
	ErrUnprocessableEntity = errors.New("unprocessable entity")

	// ErrServiceUnavailable error is used when server is busy.
	ErrServiceUnavailable = errors.New("server is busy")
)

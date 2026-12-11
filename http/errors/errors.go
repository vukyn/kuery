package errors

import (
	stdErrors "errors"
	"net/http"

	"github.com/vukyn/kuery/http/base"
)

// Default stable codes for the auth statuses. A response writer uses them when
// a 401 or 403 carries no code of its own; a client may compare against them.
const (
	CodeUnauthorized = "UNAUTHORIZED"
	CodeForbidden    = "FORBIDDEN"
)

type Error interface {
	Error() string
	Status() int
}

// Coded is an OPTIONAL companion to Error: an error that also carries a
// stable, machine-readable name for the failure ("PLACE_NOT_FOUND").
//
// ⚠️ It is a separate interface on purpose rather than a third method on
// Error. Error is exported and services may implement it themselves; adding a
// method would break every one of them at compile time for a field most of
// them do not set yet. Response writers type-assert for Coded and carry the
// code when it is there.
type Coded interface {
	Code() string
}

// Detailed is an OPTIONAL companion to Error: an error that also carries
// structured, client-facing details (for example the conflicting resource).
// Response writers type-assert for it and put a non-nil value into the
// response's data field on non-5xx responses.
//
// Separate from Error for the same reason Coded is: adding a method to Error
// would break every service that implements it.
type Detailed interface {
	Details() any
}

type errorImpl struct {
	message string
	status  int
	code    string
	details any
}

// WithCode attaches a stable error code to an error built by any constructor
// in this package, leaving its status and message untouched:
//
//	func NewPlaceNotFoundError() error {
//		return errors.WithCode(errors.NotFound("place not found"), "PLACE_NOT_FOUND")
//	}
//
// The code is what a client branches on. The message is prose for a developer
// and stays free to be reworded — which it is not, once a client has started
// matching on it.
//
// An error that is not one of this package's returns unchanged, so a caller
// can wrap unconditionally.
func WithCode(err error, code string) error {
	impl, ok := err.(*errorImpl)
	if !ok || code == "" {
		return err
	}
	return &errorImpl{message: impl.message, status: impl.status, code: code, details: impl.details}
}

// WithDetails attaches structured details to an error built by any constructor
// in this package, leaving its status, message and code untouched. Details must
// be JSON-serialisable and safe to show a client.
//
// An error that is not one of this package's, or nil details, returns the
// error unchanged, so a caller can wrap unconditionally. Composes with
// WithCode in either order.
func WithDetails(err error, details any) error {
	impl, ok := err.(*errorImpl)
	if !ok || details == nil {
		return err
	}
	return &errorImpl{message: impl.message, status: impl.status, code: impl.code, details: details}
}

// WithDefaultCode attaches code to an error built by any constructor in this
// package only when it carries no code yet. A code already set — closer to
// where the failure was decided — always wins, so a caller can apply a
// fallback code at a boundary without erasing a more specific one.
//
// An error that is not one of this package's, a nil error or an empty code
// returns unchanged, so a caller can wrap unconditionally.
func WithDefaultCode(err error, code string) error {
	impl, ok := err.(*errorImpl)
	if !ok || code == "" || impl.code != "" {
		return err
	}
	return &errorImpl{message: impl.message, status: impl.status, code: code, details: impl.details}
}

// validationError is a request-validation failure that knows its own code. It
// carries no status: it is what a model's Validate() returns, and becomes a
// 400 only when AsInvalidRequest turns it into one.
type validationError struct {
	code    string
	message string
}

func (e *validationError) Error() string { return e.message }

// Code returns the stable name a client branches on.
func (e *validationError) Code() string { return e.code }

// Validation builds a coded validation failure, for a Validate() method to
// return where it would otherwise return a plain error:
//
//	if request.Email == "" {
//		return errors.Validation("EMAIL_REQUIRED", "email is required")
//	}
//
// The message stays prose for a developer and is free to be reworded; the code
// is the contract a client translates from. The result satisfies Coded but not
// Error — pass it through AsInvalidRequest before handing it to a response
// writer, which treats an error without a status as a 500.
func Validation(code, message string) error {
	return &validationError{code: code, message: message}
}

// AsInvalidRequest turns a validation failure into the 400 a handler returns,
// keeping the failure's code when it has one: the error itself, or anything
// its wrap chain reaches, that satisfies Coded with a non-empty code.
//
// It accepts any error, so every call site can be identical whether or not the
// rule it validates has been given a code yet — a plain errors.New simply
// arrives as a 400 without one. A nil error returns nil.
func AsInvalidRequest(err error) error {
	if err == nil {
		return nil
	}
	invalid := InvalidRequest(err.Error())
	var coded Coded
	if stdErrors.As(err, &coded) && coded.Code() != "" {
		return WithCode(invalid, coded.Code())
	}
	return invalid
}

// 409
func Conflict(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusConflict,
	}
}

// 400
func InvalidRequest(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusBadRequest,
	}
}

// 500
func DatabaseError(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusInternalServerError,
	}
}

// 404
func NotFound(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusNotFound,
	}
}

// 500
func InternalServerError(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusInternalServerError,
	}
}

func Forward(res base.Response) error {
	return &errorImpl{
		message: res.Message,
		status:  res.Code,
	}
}

// 401
func Unauthorized(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusUnauthorized,
	}
}

// 403
func Forbidden(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusForbidden,
	}
}

// 429 — the caller is being rate-limited. Distinct from 400/401 so a client can
// tell "slow down" from "wrong input" and from "not signed in".
func TooManyRequests(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusTooManyRequests,
	}
}

// 503 — a dependency the endpoint needs is not configured or not reachable, and
// the caller should retry later. Distinct from 500 so a deploy that is simply
// missing an optional integration's secrets answers "not available here" rather
// than claiming the server broke.
func ServiceUnavailable(message string) error {
	return &errorImpl{
		message: message,
		status:  http.StatusServiceUnavailable,
	}
}

func (e *errorImpl) Error() string {
	return e.message
}

func (e *errorImpl) Status() int {
	return e.status
}

// Code returns the stable error name, or "" when none was attached.
func (e *errorImpl) Code() string {
	return e.code
}

// Details returns the attached details, or nil when none were attached.
func (e *errorImpl) Details() any {
	return e.details
}

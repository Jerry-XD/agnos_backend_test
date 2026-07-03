// Package apperror defines a single typed error used across the application.
// Handlers return *Error; the HTTP error handler renders it with the right
// status code and a locale-aware message. No error-as-config, no globals.
package apperror

import "net/http"

type Error struct {
	Status int    `json:"-"`
	Code   string `json:"code"`
	EN     string `json:"-"`
	TH     string `json:"-"`
	cause  error  // underlying error, logged (never serialised) — see Wrap
}

func (e *Error) Error() string { return e.EN }

// Wrap returns a copy of the error carrying the underlying cause. The cause is
// logged by the renderer but never sent to the client.
func (e *Error) Wrap(cause error) *Error {
	clone := *e
	clone.cause = cause
	return &clone
}

// Unwrap exposes the wrapped cause (for errors.Is / errors.Unwrap and logging).
func (e *Error) Unwrap() error { return e.cause }

// Is reports whether target is an *Error with the same Code. This lets
// errors.Is match a base error (e.g. ErrConflict) against a copy produced by
// WithMessage.
func (e *Error) Is(target error) bool {
	t, ok := target.(*Error)
	return ok && e.Code == t.Code
}

func (e *Error) Message(locale string) string {
	if locale == "en" {
		return e.EN
	}
	return e.TH
}

func New(status int, code, en, th string) *Error {
	return &Error{Status: status, Code: code, EN: en, TH: th}
}

// WithMessage returns a copy (not mutating the shared predefined error) with
// overridden messages, keeping status and code.
func (e *Error) WithMessage(en, th string) *Error {
	clone := *e
	clone.EN = en
	if th != "" {
		clone.TH = th
	}
	return &clone
}

// Predefined errors — extend as the domain grows.
var (
	ErrBadRequest   = New(http.StatusBadRequest, "BAD_REQUEST", "Bad request", "คำขอไม่ถูกต้อง")
	ErrUnauthorized = New(http.StatusUnauthorized, "UNAUTHORIZED", "Unauthorized", "ไม่ได้รับอนุญาต")
	ErrForbidden    = New(http.StatusForbidden, "FORBIDDEN", "Forbidden", "ไม่มีสิทธิ์เข้าถึง")
	ErrNotFound     = New(http.StatusNotFound, "NOT_FOUND", "Data not found", "ไม่พบข้อมูล")
	ErrConflict     = New(http.StatusConflict, "CONFLICT", "Data conflict", "ข้อมูลซ้ำ")
	ErrInternal     = New(http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error", "เกิดข้อผิดพลาด")
)

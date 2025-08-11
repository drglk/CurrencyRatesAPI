package models

import "errors"

var (
	ErrInternal          = errors.New("internal error")
	ErrNotFound          = errors.New("not found")
	ErrInvalidDateFormat = errors.New("invalid date format, exp format: 30/01/2006")
	ErrInvalidCharCode   = errors.New("invalid char code")
	ErrDateInFuture      = errors.New("date in the future")
	ErrMethodNotAllowed  = errors.New("method not allowed")
)

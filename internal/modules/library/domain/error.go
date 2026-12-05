package domain

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid collection input")
	ErrProfileNotFound = errors.New("profile not found")
	ErrTitleNotFound   = errors.New("active catalog title not found")
)

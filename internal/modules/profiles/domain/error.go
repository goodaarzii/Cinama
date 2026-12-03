package domain

import "errors"

var (
	ErrProfileNotFound    = errors.New("profile not found")
	ErrProfileNameTaken   = errors.New("profile name already exists")
	ErrInvalidProfileName = errors.New("profile name must be between 1 and 50 characters")
)

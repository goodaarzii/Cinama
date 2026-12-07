package domain

import "errors"

var (
	ErrInvalidInput        = errors.New("invalid review input")
	ErrTitleNotFound       = errors.New("active catalog title not found")
	ErrProfileNotFound     = errors.New("profile not found")
	ErrReviewNotFound      = errors.New("review not found")
	ErrReviewAlreadyExists = errors.New("profile already reviewed this title")
)

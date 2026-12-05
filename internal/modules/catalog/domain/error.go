package domain

import "errors"

var (
	ErrTitleNotFound     = errors.New("catalog title not found")
	ErrPersonNotFound    = errors.New("catalog person not found")
	ErrSeasonNotFound    = errors.New("catalog season not found")
	ErrNotSeries         = errors.New("catalog title is not a series")
	ErrInvalidFilter     = errors.New("invalid catalog filter")
	ErrInvalidInput      = errors.New("invalid catalog input")
	ErrConflict          = errors.New("catalog resource conflict")
	ErrReferenceNotFound = errors.New("catalog reference not found")
)

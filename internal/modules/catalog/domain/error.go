package domain

import "errors"

var (
	ErrTitleNotFound      = errors.New("catalog title not found")
	ErrGenreNotFound      = errors.New("catalog genre not found")
	ErrPersonNotFound     = errors.New("catalog person not found")
	ErrSeasonNotFound     = errors.New("catalog season not found")
	ErrEpisodeNotFound    = errors.New("catalog episode not found")
	ErrNotSeries          = errors.New("catalog title is not a series")
	ErrInvalidFilter      = errors.New("invalid catalog filter")
	ErrInvalidInput       = errors.New("invalid catalog input")
	ErrConflict           = errors.New("catalog resource conflict")
	ErrReferenceNotFound  = errors.New("catalog reference not found")
	ErrImageOwnerNotFound = errors.New("catalog image owner not found")
	ErrImageNotFound      = errors.New("catalog image not found")
)

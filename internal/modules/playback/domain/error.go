package domain

import "errors"

var (
	ErrInvalidInput    = errors.New("invalid playback input")
	ErrProfileNotFound = errors.New("playback profile not found")
	ErrNotEntitled     = errors.New("playback entitlement required")
	ErrContentNotFound = errors.New("playable content not found")
	ErrSessionNotFound = errors.New("playback session not found")
)

package domain

import "errors"

var (
	ErrPlanNotFound              = errors.New("subscription plan not found")
	ErrSubscriptionNotFound      = errors.New("subscription not found")
	ErrSubscriptionAlreadyActive = errors.New("user already has an active subscription")
	ErrInvalidInput              = errors.New("invalid subscription input")
)

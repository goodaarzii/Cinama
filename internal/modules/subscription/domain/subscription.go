package domain

import "time"

type Plan struct {
	ID           string
	Code         string
	Name         string
	Description  string
	DurationDays int32
	IsFree       bool
	CanPlay      bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

type SubscriptionStatus string

const (
	SubscriptionStatusActive    SubscriptionStatus = "active"
	SubscriptionStatusCancelled SubscriptionStatus = "cancelled"
	SubscriptionStatusExpired   SubscriptionStatus = "expired"
)

type Subscription struct {
	ID          string
	UserID      string
	Plan        Plan
	Status      SubscriptionStatus
	StartsAt    time.Time
	EndsAt      time.Time
	CancelledAt *time.Time
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

func (s Subscription) HasPlaybackAccess(at time.Time) bool {
	return s.Status == SubscriptionStatusActive && s.Plan.CanPlay &&
		!at.Before(s.StartsAt) && at.Before(s.EndsAt)
}

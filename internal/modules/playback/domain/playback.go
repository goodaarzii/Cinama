package domain

import "time"

type ContentType string

const (
	ContentTypeMovie   ContentType = "movie"
	ContentTypeEpisode ContentType = "episode"
)

type Session struct {
	ID          string
	UserID      string
	ProfileID   string
	ContentID   string
	ContentType ContentType
	StreamURL   string
	StartedAt   time.Time
}

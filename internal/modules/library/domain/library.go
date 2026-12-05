package domain

import "time"

type Collection string

const (
	CollectionFavorites Collection = "favorites"
	CollectionWatchlist Collection = "watchlist"
)

type SavedTitle struct {
	ID        string
	Title     string
	Type      string
	PosterURL *string
	SavedAt   time.Time
}

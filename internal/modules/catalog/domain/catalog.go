package domain

import "time"

type ContentType string

const (
	ContentTypeMovie  ContentType = "movie"
	ContentTypeSeries ContentType = "series"
)

type Title struct {
	ID             string
	Type           ContentType
	Title          string
	Description    string
	ReleaseDate    time.Time
	RuntimeMinutes *int32
	MaturityRating *string
	PosterURL      *string
	BackdropURL    *string
	VideoURL       *string
	IsFeatured     bool
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Archived       bool
	Genres         []Genre
	Cast           []CastMember
}

type Genre struct {
	ID   string
	Name string
	Slug string
}

type CastMember struct {
	PersonID      string
	Name          string
	Role          string
	CharacterName *string
	BillingOrder  int32
}

type Person struct {
	ID              string
	Name            string
	Biography       string
	ProfileImageURL *string
	Credits         []PersonCredit
}

type PersonCredit struct {
	Title         Title
	Role          string
	CharacterName *string
}

type Season struct {
	ID           string
	TitleID      string
	SeasonNumber int32
	Name         string
	ReleaseDate  *time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Archived     bool
}

type Episode struct {
	ID             string
	SeasonID       string
	EpisodeNumber  int32
	Title          string
	Description    string
	ReleaseDate    *time.Time
	RuntimeMinutes *int32
	VideoURL       *string
	CreatedAt      time.Time
	UpdatedAt      time.Time
	Archived       bool
}

type ImageOwnerType string

const (
	ImageOwnerTitle   ImageOwnerType = "title"
	ImageOwnerPerson  ImageOwnerType = "person"
	ImageOwnerSeason  ImageOwnerType = "season"
	ImageOwnerEpisode ImageOwnerType = "episode"
)

type CatalogImage struct {
	ID          string
	OwnerType   ImageOwnerType
	OwnerID     string
	ImageType   string
	URL         string
	AltText     string
	Attribution string
	SourceURL   string
	License     string
	SortOrder   int32
	IsPrimary   bool
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

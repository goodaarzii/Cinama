package http

import (
	"context"
	"errors"
	"net/http"
	"strconv"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type ListTitlesUseCase interface {
	Execute(context.Context, application.TitleFilter, application.PageRequest) ([]domain.Title, application.PageMetadata, error)
}

type ListFeaturedTitlesUseCase interface {
	Execute(context.Context, int32) ([]domain.Title, error)
}

type GetTitleUseCase interface {
	Execute(context.Context, string) (domain.Title, error)
}

type ListGenresUseCase interface {
	Execute(context.Context) ([]domain.Genre, error)
}

type ListPeopleUseCase interface {
	Execute(context.Context, *string, application.PageRequest) ([]domain.Person, application.PageMetadata, error)
}

type GetPersonUseCase interface {
	Execute(context.Context, string) (domain.Person, error)
}

type ListSeasonsUseCase interface {
	Execute(context.Context, string) ([]domain.Season, error)
}

type ListEpisodesUseCase interface {
	Execute(context.Context, string) ([]domain.Episode, error)
}

type Handler struct {
	listTitles   ListTitlesUseCase
	getTitle     GetTitleUseCase
	listGenres   ListGenresUseCase
	listPeople   ListPeopleUseCase
	getPerson    GetPersonUseCase
	listSeasons  ListSeasonsUseCase
	listEpisodes ListEpisodesUseCase
	listFeatured ListFeaturedTitlesUseCase
}

func NewHandler(
	listTitles ListTitlesUseCase,
	getTitle GetTitleUseCase,
	listGenres ListGenresUseCase,
	listPeople ListPeopleUseCase,
	getPerson GetPersonUseCase,
	listSeasons ListSeasonsUseCase,
	listEpisodes ListEpisodesUseCase,
	listFeatured ListFeaturedTitlesUseCase,
) *Handler {
	return &Handler{
		listTitles:   listTitles,
		getTitle:     getTitle,
		listGenres:   listGenres,
		listPeople:   listPeople,
		getPerson:    getPerson,
		listSeasons:  listSeasons,
		listEpisodes: listEpisodes,
		listFeatured: listFeatured,
	}
}

type TitleResponse struct {
	ID             string          `json:"id"`
	Type           string          `json:"type"`
	Title          string          `json:"title"`
	Description    string          `json:"description"`
	ReleaseDate    string          `json:"release_date"`
	RuntimeMinutes *int32          `json:"runtime_minutes,omitempty"`
	MaturityRating *string         `json:"maturity_rating,omitempty"`
	PosterURL      *string         `json:"poster_url,omitempty"`
	BackdropURL    *string         `json:"backdrop_url,omitempty"`
	IsFeatured     bool            `json:"is_featured"`
	CreatedAt      time.Time       `json:"created_at"`
	UpdatedAt      time.Time       `json:"updated_at"`
	Archived       bool            `json:"archived"`
	Genres         []GenreResponse `json:"genres,omitempty"`
	Cast           []CastResponse  `json:"cast,omitempty"`
}

type GenreResponse struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	Slug string `json:"slug"`
}

type CastResponse struct {
	PersonID      string  `json:"person_id"`
	Name          string  `json:"name"`
	Role          string  `json:"role"`
	CharacterName *string `json:"character_name,omitempty"`
	BillingOrder  int32   `json:"billing_order"`
}

type PersonResponse struct {
	ID              string                 `json:"id"`
	Name            string                 `json:"name"`
	Biography       string                 `json:"biography"`
	ProfileImageURL *string                `json:"profile_image_url,omitempty"`
	Credits         []PersonCreditResponse `json:"credits,omitempty"`
}

type PersonCreditResponse struct {
	Title         TitleResponse `json:"title"`
	Role          string        `json:"role"`
	CharacterName *string       `json:"character_name,omitempty"`
}

type SeasonResponse struct {
	ID           string    `json:"id"`
	TitleID      string    `json:"title_id"`
	SeasonNumber int32     `json:"season_number"`
	Name         string    `json:"name"`
	ReleaseDate  *string   `json:"release_date"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
	Archived     bool      `json:"archived"`
}

type EpisodeResponse struct {
	ID             string    `json:"id"`
	SeasonID       string    `json:"season_id"`
	EpisodeNumber  int32     `json:"episode_number"`
	Title          string    `json:"title"`
	Description    string    `json:"description"`
	ReleaseDate    *string   `json:"release_date"`
	RuntimeMinutes *int32    `json:"runtime_minutes,omitempty"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
	Archived       bool      `json:"archived"`
}

type ListTitlesResponse struct {
	Titles     []TitleResponse          `json:"titles"`
	Pagination application.PageMetadata `json:"pagination"`
}

type ListFeaturedTitlesResponse struct {
	Titles []TitleResponse `json:"titles"`
}

type ListGenresResponse struct {
	Genres []GenreResponse `json:"genres"`
}

type ListPeopleResponse struct {
	People     []PersonResponse         `json:"people"`
	Pagination application.PageMetadata `json:"pagination"`
}

type ListSeasonsResponse struct {
	Seasons []SeasonResponse `json:"seasons"`
}

type ListEpisodesResponse struct {
	Episodes []EpisodeResponse `json:"episodes"`
}

func (h *Handler) ListTitles(c *gin.Context) {
	page, ok := parsePage(c)
	if !ok {
		return
	}

	filter := application.TitleFilter{
		Search:    queryValue(c, "q"),
		Genre:     queryValue(c, "genre"),
		SortBy:    c.Query("sort"),
		SortOrder: c.Query("order"),
	}
	if contentType := queryValue(c, "type"); contentType != nil {
		value := domain.ContentType(*contentType)
		filter.Type = &value
	}
	if year := c.Query("year"); year != "" {
		parsedYear, err := strconv.ParseInt(year, 10, 32)
		if err != nil {
			c.JSON(http.StatusBadRequest, gin.H{"error": "invalid year filter"})
			return
		}
		value := int32(parsedYear)
		filter.Year = &value
	}

	titles, pagination, err := h.listTitles.Execute(c.Request.Context(), filter, page)
	if err != nil {
		writeCatalogError(c, err)
		return
	}

	response := ListTitlesResponse{Titles: make([]TitleResponse, 0, len(titles)), Pagination: pagination}
	for _, title := range titles {
		response.Titles = append(response.Titles, toTitleResponse(title))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) ListFeaturedTitles(c *gin.Context) {
	var limit int32
	if value, exists := c.GetQuery("limit"); exists {
		parsed, err := strconv.ParseInt(value, 10, 32)
		if err != nil || parsed < 1 || parsed > int64(application.MaxFeaturedTitlesLimit) {
			c.JSON(http.StatusBadRequest, gin.H{"error": "limit must be an integer between 1 and 20"})
			return
		}
		limit = int32(parsed)
	}
	titles, err := h.listFeatured.Execute(c.Request.Context(), limit)
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	response := ListFeaturedTitlesResponse{Titles: make([]TitleResponse, 0, len(titles))}
	for _, title := range titles {
		response.Titles = append(response.Titles, toTitleResponse(title))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetTitle(c *gin.Context) {
	title, err := h.getTitle.Execute(c.Request.Context(), c.Param("titleID"))
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toTitleResponse(title))
}

func (h *Handler) ListGenres(c *gin.Context) {
	genres, err := h.listGenres.Execute(c.Request.Context())
	if err != nil {
		writeCatalogError(c, err)
		return
	}

	response := ListGenresResponse{Genres: make([]GenreResponse, 0, len(genres))}
	for _, genre := range genres {
		response.Genres = append(response.Genres, toGenreResponse(genre))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) ListPeople(c *gin.Context) {
	page, ok := parsePage(c)
	if !ok {
		return
	}

	people, pagination, err := h.listPeople.Execute(c.Request.Context(), queryValue(c, "q"), page)
	if err != nil {
		writeCatalogError(c, err)
		return
	}

	response := ListPeopleResponse{People: make([]PersonResponse, 0, len(people)), Pagination: pagination}
	for _, person := range people {
		response.People = append(response.People, toPersonResponse(person))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) GetPerson(c *gin.Context) {
	person, err := h.getPerson.Execute(c.Request.Context(), c.Param("personID"))
	if err != nil {
		writeCatalogError(c, err)
		return
	}
	c.JSON(http.StatusOK, toPersonResponse(person))
}

func (h *Handler) ListSeasons(c *gin.Context) {
	seasons, err := h.listSeasons.Execute(c.Request.Context(), c.Param("titleID"))
	if err != nil {
		writeCatalogError(c, err)
		return
	}

	response := ListSeasonsResponse{Seasons: make([]SeasonResponse, 0, len(seasons))}
	for _, season := range seasons {
		response.Seasons = append(response.Seasons, toSeasonResponse(season))
	}
	c.JSON(http.StatusOK, response)
}

func (h *Handler) ListEpisodes(c *gin.Context) {
	episodes, err := h.listEpisodes.Execute(c.Request.Context(), c.Param("seasonID"))
	if err != nil {
		writeCatalogError(c, err)
		return
	}

	response := ListEpisodesResponse{Episodes: make([]EpisodeResponse, 0, len(episodes))}
	for _, episode := range episodes {
		response.Episodes = append(response.Episodes, toEpisodeResponse(episode))
	}
	c.JSON(http.StatusOK, response)
}

func parsePage(c *gin.Context) (application.PageRequest, bool) {
	page, err := parsePageValue(c.Query("page"), 1)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page must be a positive integer"})
		return application.PageRequest{}, false
	}
	pageSize, err := parsePageValue(c.Query("page_size"), int64(application.DefaultPageSize))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "page_size must be a positive integer"})
		return application.PageRequest{}, false
	}
	if page > int64(^uint32(0)>>1) || pageSize > int64(^uint32(0)>>1) {
		c.JSON(http.StatusBadRequest, gin.H{"error": "pagination value is too large"})
		return application.PageRequest{}, false
	}
	return application.PageRequest{Page: int32(page), PageSize: int32(pageSize)}, true
}

func parsePageValue(value string, defaultValue int64) (int64, error) {
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseInt(value, 10, 64)
	if err != nil || parsed < 1 {
		return 0, errors.New("invalid pagination value")
	}
	return parsed, nil
}

func queryValue(c *gin.Context, key string) *string {
	value, exists := c.GetQuery(key)
	if !exists {
		return nil
	}
	return &value
}

func toTitleResponse(title domain.Title) TitleResponse {
	response := TitleResponse{
		ID:             title.ID,
		Type:           string(title.Type),
		Title:          title.Title,
		Description:    title.Description,
		ReleaseDate:    title.ReleaseDate.Format("2006-01-02"),
		RuntimeMinutes: title.RuntimeMinutes,
		MaturityRating: title.MaturityRating,
		PosterURL:      title.PosterURL,
		BackdropURL:    title.BackdropURL,
		IsFeatured:     title.IsFeatured,
		CreatedAt:      title.CreatedAt,
		UpdatedAt:      title.UpdatedAt,
		Archived:       title.Archived,
	}
	if title.Genres != nil {
		response.Genres = make([]GenreResponse, 0, len(title.Genres))
		for _, genre := range title.Genres {
			response.Genres = append(response.Genres, toGenreResponse(genre))
		}
	}
	if title.Cast != nil {
		response.Cast = make([]CastResponse, 0, len(title.Cast))
		for _, member := range title.Cast {
			response.Cast = append(response.Cast, CastResponse{
				PersonID:      member.PersonID,
				Name:          member.Name,
				Role:          member.Role,
				CharacterName: member.CharacterName,
				BillingOrder:  member.BillingOrder,
			})
		}
	}
	return response
}

func toGenreResponse(genre domain.Genre) GenreResponse {
	return GenreResponse{ID: genre.ID, Name: genre.Name, Slug: genre.Slug}
}

func toPersonResponse(person domain.Person) PersonResponse {
	response := PersonResponse{
		ID:              person.ID,
		Name:            person.Name,
		Biography:       person.Biography,
		ProfileImageURL: person.ProfileImageURL,
	}
	if person.Credits != nil {
		response.Credits = make([]PersonCreditResponse, 0, len(person.Credits))
		for _, credit := range person.Credits {
			response.Credits = append(response.Credits, PersonCreditResponse{
				Title:         toTitleResponse(credit.Title),
				Role:          credit.Role,
				CharacterName: credit.CharacterName,
			})
		}
	}
	return response
}

func toSeasonResponse(season domain.Season) SeasonResponse {
	return SeasonResponse{
		ID:           season.ID,
		TitleID:      season.TitleID,
		SeasonNumber: season.SeasonNumber,
		Name:         season.Name,
		ReleaseDate:  dateString(season.ReleaseDate),
		CreatedAt:    season.CreatedAt,
		UpdatedAt:    season.UpdatedAt,
		Archived:     season.Archived,
	}
}

func toEpisodeResponse(episode domain.Episode) EpisodeResponse {
	return EpisodeResponse{
		ID:             episode.ID,
		SeasonID:       episode.SeasonID,
		EpisodeNumber:  episode.EpisodeNumber,
		Title:          episode.Title,
		Description:    episode.Description,
		ReleaseDate:    dateString(episode.ReleaseDate),
		RuntimeMinutes: episode.RuntimeMinutes,
		CreatedAt:      episode.CreatedAt,
		UpdatedAt:      episode.UpdatedAt,
		Archived:       episode.Archived,
	}
}

func dateString(value *time.Time) *string {
	if value == nil {
		return nil
	}
	formatted := value.Format("2006-01-02")
	return &formatted
}

func writeCatalogError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, domain.ErrInvalidFilter):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid catalog filter or pagination"})
	case errors.Is(err, domain.ErrInvalidInput):
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid catalog input"})
	case errors.Is(err, domain.ErrConflict):
		c.JSON(http.StatusConflict, gin.H{"error": "catalog resource already exists"})
	case errors.Is(err, domain.ErrTitleNotFound), errors.Is(err, domain.ErrGenreNotFound), errors.Is(err, domain.ErrPersonNotFound),
		errors.Is(err, domain.ErrSeasonNotFound), errors.Is(err, domain.ErrEpisodeNotFound),
		errors.Is(err, domain.ErrImageOwnerNotFound), errors.Is(err, domain.ErrImageNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "catalog resource not found"})
	case errors.Is(err, domain.ErrReferenceNotFound):
		c.JSON(http.StatusNotFound, gin.H{"error": "catalog reference not found"})
	case errors.Is(err, domain.ErrNotSeries):
		c.JSON(http.StatusBadRequest, gin.H{"error": "seasons and episodes are available for series only"})
	default:
		c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
	}
}

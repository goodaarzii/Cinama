package postgres

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type CatalogRepository struct {
	queries *db.Queries
	pool    *pgxpool.Pool
}

func NewCatalogRepository(pool *pgxpool.Pool, queries *db.Queries) *CatalogRepository {
	return &CatalogRepository{queries: queries, pool: pool}
}

func (r *CatalogRepository) ListTitles(
	ctx context.Context,
	filter application.TitleFilter,
	page application.PageRequest,
) ([]domain.Title, int64, error) {
	rows, err := r.queries.ListCatalogTitles(ctx, db.ListCatalogTitlesParams{
		Search:      nullableText(filter.Search),
		ContentType: nullableContentType(filter.Type),
		Year:        nullableInt32(filter.Year),
		GenreSlug:   nullableText(filter.Genre),
		SortBy:      filter.SortBy,
		SortOrder:   filter.SortOrder,
		PageOffset:  page.Offset,
		PageSize:    page.PageSize,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list catalog titles: %w", err)
	}

	totalCount, err := r.queries.CountCatalogTitles(ctx, db.CountCatalogTitlesParams{
		Search:      nullableText(filter.Search),
		ContentType: nullableContentType(filter.Type),
		Year:        nullableInt32(filter.Year),
		GenreSlug:   nullableText(filter.Genre),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count catalog titles: %w", err)
	}

	titles := make([]domain.Title, 0, len(rows))
	for _, row := range rows {
		titles = append(titles, toDomainTitle(
			row.ID,
			row.Type,
			row.Title,
			row.Description,
			row.ReleaseDate,
			row.RuntimeMinutes,
			row.MaturityRating,
			textFromString(row.PosterUrl),
			textFromString(row.BackdropUrl),
			pgtype.Text{},
			row.IsFeatured,
			row.CreatedAt,
			row.UpdatedAt,
		))
	}

	return titles, totalCount, nil
}

func (r *CatalogRepository) GetTitleByID(
	ctx context.Context,
	titleID string,
) (domain.Title, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return domain.Title{}, domain.ErrTitleNotFound
	}

	row, err := r.queries.GetCatalogTitleByID(ctx, parsedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Title{}, domain.ErrTitleNotFound
		}
		return domain.Title{}, fmt.Errorf("get catalog title by id: %w", err)
	}

	return toDomainTitle(
		row.ID,
		row.Type,
		row.Title,
		row.Description,
		row.ReleaseDate,
		row.RuntimeMinutes,
		row.MaturityRating,
		textFromString(row.PosterUrl),
		textFromString(row.BackdropUrl),
		pgtype.Text{},
		row.IsFeatured,
		row.CreatedAt,
		row.UpdatedAt,
	), nil
}

func (r *CatalogRepository) ListFeaturedTitles(ctx context.Context, limit int32) ([]domain.Title, error) {
	rows, err := r.queries.ListFeaturedCatalogTitles(ctx, limit)
	if err != nil {
		return nil, fmt.Errorf("list featured catalog titles: %w", err)
	}
	titles := make([]domain.Title, 0, len(rows))
	for _, row := range rows {
		titles = append(titles, toDomainTitle(
			row.ID,
			row.Type,
			row.Title,
			row.Description,
			row.ReleaseDate,
			row.RuntimeMinutes,
			row.MaturityRating,
			textFromString(row.PosterUrl),
			textFromString(row.BackdropUrl),
			pgtype.Text{},
			row.IsFeatured,
			row.CreatedAt,
			row.UpdatedAt,
		))
	}
	return titles, nil
}

func (r *CatalogRepository) ListGenres(ctx context.Context) ([]domain.Genre, error) {
	rows, err := r.queries.ListGenres(ctx)
	if err != nil {
		return nil, fmt.Errorf("list catalog genres: %w", err)
	}

	genres := make([]domain.Genre, 0, len(rows))
	for _, row := range rows {
		genres = append(genres, domain.Genre{ID: row.ID, Name: row.Name, Slug: row.Slug})
	}
	return genres, nil
}

func (r *CatalogRepository) ListGenresByTitleID(
	ctx context.Context,
	titleID string,
) ([]domain.Genre, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return nil, domain.ErrTitleNotFound
	}

	rows, err := r.queries.ListGenresByTitleID(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("list genres for title: %w", err)
	}

	genres := make([]domain.Genre, 0, len(rows))
	for _, row := range rows {
		genres = append(genres, domain.Genre{ID: row.ID, Name: row.Name, Slug: row.Slug})
	}
	return genres, nil
}

func (r *CatalogRepository) ListCastByTitleID(
	ctx context.Context,
	titleID string,
) ([]domain.CastMember, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return nil, domain.ErrTitleNotFound
	}

	rows, err := r.queries.ListTitleCast(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("list title cast: %w", err)
	}

	cast := make([]domain.CastMember, 0, len(rows))
	for _, row := range rows {
		cast = append(cast, domain.CastMember{
			PersonID:      row.PersonID,
			Name:          row.Name,
			Role:          row.Role,
			CharacterName: nullableString(row.CharacterName),
			BillingOrder:  row.BillingOrder,
		})
	}
	return cast, nil
}

func (r *CatalogRepository) ListPeople(
	ctx context.Context,
	search *string,
	page application.PageRequest,
) ([]domain.Person, int64, error) {
	rows, err := r.queries.ListCatalogPeople(ctx, db.ListCatalogPeopleParams{
		Search:     nullableText(search),
		PageOffset: page.Offset,
		PageSize:   page.PageSize,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("list catalog people: %w", err)
	}

	totalCount, err := r.queries.CountCatalogPeople(ctx, nullableText(search))
	if err != nil {
		return nil, 0, fmt.Errorf("count catalog people: %w", err)
	}

	people := make([]domain.Person, 0, len(rows))
	for _, row := range rows {
		people = append(people, domain.Person{
			ID:              row.ID,
			Name:            row.Name,
			Biography:       row.Biography,
			ProfileImageURL: optionalString(row.ProfileImageUrl),
		})
	}
	return people, totalCount, nil
}

func (r *CatalogRepository) GetPersonByID(
	ctx context.Context,
	personID string,
) (domain.Person, error) {
	parsedID, err := parseUUID(personID)
	if err != nil {
		return domain.Person{}, domain.ErrPersonNotFound
	}

	row, err := r.queries.GetCatalogPersonByID(ctx, parsedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Person{}, domain.ErrPersonNotFound
		}
		return domain.Person{}, fmt.Errorf("get catalog person by id: %w", err)
	}

	return domain.Person{
		ID:              row.ID,
		Name:            row.Name,
		Biography:       row.Biography,
		ProfileImageURL: optionalString(row.ProfileImageUrl),
	}, nil
}

func (r *CatalogRepository) ListPersonCredits(
	ctx context.Context,
	personID string,
) ([]domain.PersonCredit, error) {
	parsedID, err := parseUUID(personID)
	if err != nil {
		return nil, domain.ErrPersonNotFound
	}
	rows, err := r.queries.ListCatalogPersonCredits(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("list catalog person credits: %w", err)
	}
	credits := make([]domain.PersonCredit, 0, len(rows))
	for _, row := range rows {
		credits = append(credits, domain.PersonCredit{
			Title: toDomainTitle(
				row.ID,
				row.Type,
				row.Title,
				row.Description,
				row.ReleaseDate,
				row.RuntimeMinutes,
				row.MaturityRating,
				textFromString(row.PosterUrl),
				textFromString(row.BackdropUrl),
				pgtype.Text{},
				row.IsFeatured,
				row.CreatedAt,
				row.UpdatedAt,
			),
			Role:          row.Role,
			CharacterName: nullableString(row.CharacterName),
		})
	}
	return credits, nil
}

func (r *CatalogRepository) ListSeasonsByTitleID(
	ctx context.Context,
	titleID string,
) ([]domain.Season, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return nil, domain.ErrTitleNotFound
	}

	rows, err := r.queries.ListSeasonsByTitleID(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("list seasons by title id: %w", err)
	}

	seasons := make([]domain.Season, 0, len(rows))
	for _, row := range rows {
		seasons = append(seasons, domain.Season{
			ID:           row.ID,
			TitleID:      row.TitleID,
			SeasonNumber: row.SeasonNumber,
			Name:         row.Name,
			ReleaseDate:  nullableDate(row.ReleaseDate),
			CreatedAt:    row.CreatedAt.Time,
			UpdatedAt:    row.UpdatedAt.Time,
		})
	}
	return seasons, nil
}

func (r *CatalogRepository) GetSeasonByID(
	ctx context.Context,
	seasonID string,
) (domain.Season, error) {
	parsedID, err := parseUUID(seasonID)
	if err != nil {
		return domain.Season{}, domain.ErrSeasonNotFound
	}

	row, err := r.queries.GetSeasonByID(ctx, parsedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Season{}, domain.ErrSeasonNotFound
		}
		return domain.Season{}, fmt.Errorf("get season by id: %w", err)
	}

	return domain.Season{
		ID:           row.ID,
		TitleID:      row.TitleID,
		SeasonNumber: row.SeasonNumber,
		Name:         row.Name,
		ReleaseDate:  nullableDate(row.ReleaseDate),
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

func (r *CatalogRepository) ListEpisodesBySeasonID(
	ctx context.Context,
	seasonID string,
) ([]domain.Episode, error) {
	parsedID, err := parseUUID(seasonID)
	if err != nil {
		return nil, domain.ErrSeasonNotFound
	}

	rows, err := r.queries.ListEpisodesBySeasonID(ctx, parsedID)
	if err != nil {
		return nil, fmt.Errorf("list episodes by season id: %w", err)
	}

	episodes := make([]domain.Episode, 0, len(rows))
	for _, row := range rows {
		episodes = append(episodes, domain.Episode{
			ID:             row.ID,
			SeasonID:       row.SeasonID,
			EpisodeNumber:  row.EpisodeNumber,
			Title:          row.Title,
			Description:    row.Description,
			ReleaseDate:    nullableDate(row.ReleaseDate),
			RuntimeMinutes: nullableInt32FromPg(row.RuntimeMinutes),
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
		})
	}
	return episodes, nil
}

func (r *CatalogRepository) CreateTitle(
	ctx context.Context,
	input application.CreateTitleInput,
) (domain.Title, error) {
	genreIDs := make([]pgtype.UUID, len(input.GenreIDs))
	for index, id := range input.GenreIDs {
		parsedID, err := parseUUID(id)
		if err != nil {
			return domain.Title{}, domain.ErrInvalidInput
		}
		genreIDs[index] = parsedID
	}
	personIDs := make([]pgtype.UUID, len(input.Cast))
	for index, member := range input.Cast {
		parsedID, err := parseUUID(member.PersonID)
		if err != nil {
			return domain.Title{}, domain.ErrInvalidInput
		}
		personIDs[index] = parsedID
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Title{}, fmt.Errorf("begin create catalog title transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)

	row, err := queries.CreateCatalogTitle(ctx, db.CreateCatalogTitleParams{
		ContentType:    string(input.Type),
		Title:          input.Title,
		Description:    input.Description,
		ReleaseDate:    pgtype.Date{Time: input.ReleaseDate, Valid: true},
		RuntimeMinutes: nullableInt32(input.RuntimeMinutes),
		MaturityRating: nullableText(input.MaturityRating),
		VideoUrl:       nullableText(input.VideoURL),
		IsFeatured:     input.IsFeatured,
	})
	if err != nil {
		return domain.Title{}, mapCatalogWriteError(err)
	}
	titleID, err := parseUUID(row.ID)
	if err != nil {
		return domain.Title{}, fmt.Errorf("parse created catalog title id: %w", err)
	}
	for _, genreID := range genreIDs {
		if err := queries.AddCatalogTitleGenre(ctx, db.AddCatalogTitleGenreParams{
			TitleID: titleID,
			GenreID: genreID,
		}); err != nil {
			return domain.Title{}, mapCatalogWriteError(err)
		}
	}
	for index, member := range input.Cast {
		if err := queries.AddCatalogTitleCast(ctx, db.AddCatalogTitleCastParams{
			TitleID:       titleID,
			PersonID:      personIDs[index],
			Role:          member.Role,
			CharacterName: nullableText(member.CharacterName),
			BillingOrder:  member.BillingOrder,
		}); err != nil {
			return domain.Title{}, mapCatalogWriteError(err)
		}
	}

	genres, err := queries.ListGenresByTitleID(ctx, titleID)
	if err != nil {
		return domain.Title{}, fmt.Errorf("load created title genres: %w", err)
	}
	cast, err := queries.ListTitleCast(ctx, titleID)
	if err != nil {
		return domain.Title{}, fmt.Errorf("load created title cast: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Title{}, fmt.Errorf("commit create catalog title transaction: %w", err)
	}

	title := toDomainTitle(
		row.ID,
		row.Type,
		row.Title,
		row.Description,
		row.ReleaseDate,
		row.RuntimeMinutes,
		row.MaturityRating,
		pgtype.Text{},
		pgtype.Text{},
		row.VideoUrl,
		row.IsFeatured,
		row.CreatedAt,
		row.UpdatedAt,
	)
	title.Genres = make([]domain.Genre, 0, len(genres))
	for _, genre := range genres {
		title.Genres = append(title.Genres, domain.Genre{ID: genre.ID, Name: genre.Name, Slug: genre.Slug})
	}
	title.Cast = make([]domain.CastMember, 0, len(cast))
	for _, member := range cast {
		title.Cast = append(title.Cast, domain.CastMember{
			PersonID:      member.PersonID,
			Name:          member.Name,
			Role:          member.Role,
			CharacterName: nullableString(member.CharacterName),
			BillingOrder:  member.BillingOrder,
		})
	}
	return title, nil
}

func (r *CatalogRepository) CreateGenre(
	ctx context.Context,
	input application.CreateGenreInput,
) (domain.Genre, error) {
	row, err := r.queries.CreateCatalogGenre(ctx, db.CreateCatalogGenreParams{
		Name: input.Name,
		Slug: input.Slug,
	})
	if err != nil {
		return domain.Genre{}, mapCatalogWriteError(err)
	}
	return domain.Genre{ID: row.ID, Name: row.Name, Slug: row.Slug}, nil
}

func (r *CatalogRepository) CreatePerson(
	ctx context.Context,
	input application.CreatePersonInput,
) (domain.Person, error) {
	row, err := r.queries.CreateCatalogPerson(ctx, db.CreateCatalogPersonParams{
		Name:      input.Name,
		Biography: input.Biography,
	})
	if err != nil {
		return domain.Person{}, mapCatalogWriteError(err)
	}
	return domain.Person{
		ID:        row.ID,
		Name:      row.Name,
		Biography: row.Biography,
	}, nil
}

func (r *CatalogRepository) CreateSeason(
	ctx context.Context,
	titleID string,
	input application.CreateSeasonInput,
) (domain.Season, error) {
	parsedTitleID, err := parseUUID(titleID)
	if err != nil {
		return domain.Season{}, domain.ErrTitleNotFound
	}
	row, err := r.queries.CreateCatalogSeason(ctx, db.CreateCatalogSeasonParams{
		TitleID:      parsedTitleID,
		SeasonNumber: input.SeasonNumber,
		Name:         input.Name,
		ReleaseDate:  nullableDateParam(input.ReleaseDate),
	})
	if err != nil {
		return domain.Season{}, mapCatalogWriteError(err)
	}
	return domain.Season{
		ID:           row.ID,
		TitleID:      row.TitleID,
		SeasonNumber: row.SeasonNumber,
		Name:         row.Name,
		ReleaseDate:  nullableDate(row.ReleaseDate),
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
	}, nil
}

func (r *CatalogRepository) CreateEpisode(
	ctx context.Context,
	seasonID string,
	input application.CreateEpisodeInput,
) (domain.Episode, error) {
	parsedSeasonID, err := parseUUID(seasonID)
	if err != nil {
		return domain.Episode{}, domain.ErrSeasonNotFound
	}
	row, err := r.queries.CreateCatalogEpisode(ctx, db.CreateCatalogEpisodeParams{
		SeasonID:       parsedSeasonID,
		EpisodeNumber:  input.EpisodeNumber,
		Title:          input.Title,
		Description:    input.Description,
		ReleaseDate:    nullableDateParam(input.ReleaseDate),
		RuntimeMinutes: nullableInt32(input.RuntimeMinutes),
		VideoUrl:       nullableText(input.VideoURL),
	})
	if err != nil {
		return domain.Episode{}, mapCatalogWriteError(err)
	}
	return domain.Episode{
		ID:             row.ID,
		SeasonID:       row.SeasonID,
		EpisodeNumber:  row.EpisodeNumber,
		Title:          row.Title,
		Description:    row.Description,
		ReleaseDate:    nullableDate(row.ReleaseDate),
		RuntimeMinutes: nullableInt32FromPg(row.RuntimeMinutes),
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
	}, nil
}

func mapCatalogWriteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) {
		switch pgErr.Code {
		case "23505":
			return domain.ErrConflict
		case "23503":
			return domain.ErrReferenceNotFound
		case "23514", "22001":
			return domain.ErrInvalidInput
		}
	}
	return fmt.Errorf("write catalog resource: %w", err)
}

func parseUUID(id string) (pgtype.UUID, error) {
	var parsedID pgtype.UUID
	if err := parsedID.Scan(id); err != nil {
		return pgtype.UUID{}, err
	}
	return parsedID, nil
}

func nullableText(value *string) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: *value, Valid: true}
}

func nullableContentType(value *domain.ContentType) pgtype.Text {
	if value == nil {
		return pgtype.Text{}
	}
	return pgtype.Text{String: string(*value), Valid: true}
}

func nullableInt32(value *int32) pgtype.Int4 {
	if value == nil {
		return pgtype.Int4{}
	}
	return pgtype.Int4{Int32: *value, Valid: true}
}

func nullableDateParam(value *time.Time) pgtype.Date {
	if value == nil {
		return pgtype.Date{}
	}
	return pgtype.Date{Time: *value, Valid: true}
}

func toDomainTitle(
	id string,
	contentType string,
	title string,
	description string,
	releaseDate pgtype.Date,
	runtimeMinutes pgtype.Int4,
	maturityRating pgtype.Text,
	posterURL pgtype.Text,
	backdropURL pgtype.Text,
	videoURL pgtype.Text,
	isFeatured bool,
	createdAt pgtype.Timestamptz,
	updatedAt pgtype.Timestamptz,
) domain.Title {
	return domain.Title{
		ID:             id,
		Type:           domain.ContentType(contentType),
		Title:          title,
		Description:    description,
		ReleaseDate:    releaseDate.Time,
		RuntimeMinutes: nullableInt32FromPg(runtimeMinutes),
		MaturityRating: nullableString(maturityRating),
		PosterURL:      nullableString(posterURL),
		BackdropURL:    nullableString(backdropURL),
		VideoURL:       nullableString(videoURL),
		IsFeatured:     isFeatured,
		CreatedAt:      createdAt.Time,
		UpdatedAt:      updatedAt.Time,
	}
}

func nullableInt32FromPg(value pgtype.Int4) *int32 {
	if !value.Valid {
		return nil
	}
	converted := value.Int32
	return &converted
}

func nullableString(value pgtype.Text) *string {
	if !value.Valid {
		return nil
	}
	converted := value.String
	return &converted
}

func textFromString(value string) pgtype.Text {
	if value == "" {
		return pgtype.Text{}
	}
	return pgtype.Text{String: value, Valid: true}
}

func optionalString(value string) *string {
	if value == "" {
		return nil
	}
	return &value
}

func nullableDate(value pgtype.Date) *time.Time {
	if !value.Valid {
		return nil
	}
	converted := value.Time
	return &converted
}

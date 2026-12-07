package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
)

func (r *CatalogRepository) ListAdminTitles(
	ctx context.Context,
	filter application.TitleFilter,
	page application.PageRequest,
	includeArchived bool,
) ([]domain.Title, int64, error) {
	params := db.ListAdminCatalogTitlesParams{
		Search:          nullableText(filter.Search),
		ContentType:     nullableContentType(filter.Type),
		IncludeArchived: includeArchived,
		PageOffset:      page.Offset,
		PageSize:        page.PageSize,
	}
	rows, err := r.queries.ListAdminCatalogTitles(ctx, params)
	if err != nil {
		return nil, 0, fmt.Errorf("list admin catalog titles: %w", err)
	}
	totalCount, err := r.queries.CountAdminCatalogTitles(ctx, db.CountAdminCatalogTitlesParams{
		Search:          params.Search,
		ContentType:     params.ContentType,
		IncludeArchived: includeArchived,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("count admin catalog titles: %w", err)
	}
	titles := make([]domain.Title, 0, len(rows))
	for _, row := range rows {
		title := toDomainTitle(
			row.ID,
			row.Type,
			row.Title,
			row.Description,
			row.ReleaseDate,
			row.RuntimeMinutes,
			row.MaturityRating,
			textFromString(row.PosterUrl),
			textFromString(row.BackdropUrl),
			row.VideoUrl,
			row.IsFeatured,
			row.CreatedAt,
			row.UpdatedAt,
		)
		title.Archived = row.ArchivedAt.Valid
		titles = append(titles, title)
	}
	return titles, totalCount, nil
}

func (r *CatalogRepository) GetAdminTitleByID(ctx context.Context, titleID string) (domain.Title, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return domain.Title{}, domain.ErrTitleNotFound
	}
	row, err := r.queries.GetAdminCatalogTitleByID(ctx, parsedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Title{}, domain.ErrTitleNotFound
		}
		return domain.Title{}, fmt.Errorf("get admin catalog title by id: %w", err)
	}
	title := toDomainTitle(
		row.ID,
		row.Type,
		row.Title,
		row.Description,
		row.ReleaseDate,
		row.RuntimeMinutes,
		row.MaturityRating,
		textFromString(row.PosterUrl),
		textFromString(row.BackdropUrl),
		row.VideoUrl,
		row.IsFeatured,
		row.CreatedAt,
		row.UpdatedAt,
	)
	title.Archived = row.ArchivedAt.Valid
	return title, nil
}

func (r *CatalogRepository) ListAdminSeasonsByTitleID(
	ctx context.Context,
	titleID string,
	includeArchived bool,
) ([]domain.Season, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return nil, domain.ErrTitleNotFound
	}
	rows, err := r.queries.ListAdminSeasonsByTitleID(ctx, db.ListAdminSeasonsByTitleIDParams{
		TitleID:         parsedID,
		IncludeArchived: includeArchived,
	})
	if err != nil {
		return nil, fmt.Errorf("list admin catalog seasons: %w", err)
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
			Archived:     row.ArchivedAt.Valid,
		})
	}
	return seasons, nil
}

func (r *CatalogRepository) GetAdminSeasonByID(ctx context.Context, seasonID string) (domain.Season, error) {
	parsedID, err := parseUUID(seasonID)
	if err != nil {
		return domain.Season{}, domain.ErrSeasonNotFound
	}
	row, err := r.queries.GetAdminSeasonByID(ctx, parsedID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Season{}, domain.ErrSeasonNotFound
		}
		return domain.Season{}, fmt.Errorf("get admin catalog season by id: %w", err)
	}
	return domain.Season{
		ID:           row.ID,
		TitleID:      row.TitleID,
		SeasonNumber: row.SeasonNumber,
		Name:         row.Name,
		ReleaseDate:  nullableDate(row.ReleaseDate),
		CreatedAt:    row.CreatedAt.Time,
		UpdatedAt:    row.UpdatedAt.Time,
		Archived:     row.ArchivedAt.Valid,
	}, nil
}

func (r *CatalogRepository) ListAdminEpisodesBySeasonID(
	ctx context.Context,
	seasonID string,
	includeArchived bool,
) ([]domain.Episode, error) {
	parsedID, err := parseUUID(seasonID)
	if err != nil {
		return nil, domain.ErrSeasonNotFound
	}
	rows, err := r.queries.ListAdminEpisodesBySeasonID(ctx, db.ListAdminEpisodesBySeasonIDParams{
		SeasonID:        parsedID,
		IncludeArchived: includeArchived,
	})
	if err != nil {
		return nil, fmt.Errorf("list admin catalog episodes: %w", err)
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
			VideoURL:       nullableString(row.VideoUrl),
			CreatedAt:      row.CreatedAt.Time,
			UpdatedAt:      row.UpdatedAt.Time,
			Archived:       row.ArchivedAt.Valid,
		})
	}
	return episodes, nil
}

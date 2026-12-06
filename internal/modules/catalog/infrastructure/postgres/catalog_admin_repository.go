package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/application"
	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
	db "github.com/goodaarzii/Cinama/internal/platform/postgres/sqlc"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
)

func (r *CatalogRepository) UpdateTitle(
	ctx context.Context,
	titleID string,
	input application.UpdateTitleInput,
) (domain.Title, error) {
	parsedID, err := parseUUID(titleID)
	if err != nil {
		return domain.Title{}, domain.ErrTitleNotFound
	}
	genreIDs, err := parseCatalogIDs(input.GenreIDs)
	if err != nil {
		return domain.Title{}, err
	}
	personIDs, err := parseCastPersonIDs(input.Cast)
	if err != nil {
		return domain.Title{}, err
	}

	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return domain.Title{}, fmt.Errorf("begin update catalog title transaction: %w", err)
	}
	defer tx.Rollback(ctx)
	queries := r.queries.WithTx(tx)

	row, err := queries.UpdateCatalogTitle(ctx, db.UpdateCatalogTitleParams{
		TitleSet:          input.Title.Set,
		Title:             patchStringValue(input.Title),
		DescriptionSet:    input.Description.Set,
		Description:       patchStringValue(input.Description),
		ReleaseDateSet:    input.ReleaseDate.Set,
		ReleaseDate:       nullableDateParam(input.ReleaseDate.Value),
		RuntimeMinutesSet: input.RuntimeMinutes.Set,
		RuntimeMinutes:    nullableInt32(input.RuntimeMinutes.Value),
		MaturityRatingSet: input.MaturityRating.Set,
		MaturityRating:    nullableText(input.MaturityRating.Value),
		PosterUrlSet:      input.PosterURL.Set,
		PosterUrl:         nullableText(input.PosterURL.Value),
		BackdropUrlSet:    input.BackdropURL.Set,
		BackdropUrl:       nullableText(input.BackdropURL.Value),
		VideoUrlSet:       input.VideoURL.Set,
		VideoUrl:          nullableText(input.VideoURL.Value),
		ArchivedSet:       input.Archived.Set,
		Archived:          patchBoolValue(input.Archived),
		ID:                parsedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Title{}, domain.ErrTitleNotFound
		}
		return domain.Title{}, mapCatalogWriteError(err)
	}

	if input.GenreIDs.Set {
		if err := queries.DeleteCatalogTitleGenres(ctx, parsedID); err != nil {
			return domain.Title{}, fmt.Errorf("replace catalog title genres: %w", err)
		}
		for _, genreID := range genreIDs {
			if err := queries.AddCatalogTitleGenre(ctx, db.AddCatalogTitleGenreParams{TitleID: parsedID, GenreID: genreID}); err != nil {
				return domain.Title{}, mapCatalogWriteError(err)
			}
		}
	}
	if input.Cast.Set {
		if err := queries.DeleteCatalogTitleCast(ctx, parsedID); err != nil {
			return domain.Title{}, fmt.Errorf("replace catalog title cast: %w", err)
		}
		for index, member := range *input.Cast.Value {
			if err := queries.AddCatalogTitleCast(ctx, db.AddCatalogTitleCastParams{
				TitleID:       parsedID,
				PersonID:      personIDs[index],
				Role:          member.Role,
				CharacterName: nullableText(member.CharacterName),
				BillingOrder:  member.BillingOrder,
			}); err != nil {
				return domain.Title{}, mapCatalogWriteError(err)
			}
		}
	}

	genres, err := queries.ListGenresByTitleID(ctx, parsedID)
	if err != nil {
		return domain.Title{}, fmt.Errorf("load updated catalog title genres: %w", err)
	}
	cast, err := queries.ListTitleCast(ctx, parsedID)
	if err != nil {
		return domain.Title{}, fmt.Errorf("load updated catalog title cast: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return domain.Title{}, fmt.Errorf("commit update catalog title transaction: %w", err)
	}

	title := toDomainTitle(
		row.ID,
		row.Type,
		row.Title,
		row.Description,
		row.ReleaseDate,
		row.RuntimeMinutes,
		row.MaturityRating,
		row.PosterUrl,
		row.BackdropUrl,
		row.VideoUrl,
		row.CreatedAt,
		row.UpdatedAt,
	)
	title.Archived = row.ArchivedAt.Valid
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

func (r *CatalogRepository) UpdateGenre(
	ctx context.Context,
	genreID string,
	input application.UpdateGenreInput,
) (domain.Genre, error) {
	parsedID, err := parseUUID(genreID)
	if err != nil {
		return domain.Genre{}, domain.ErrGenreNotFound
	}
	row, err := r.queries.UpdateCatalogGenre(ctx, db.UpdateCatalogGenreParams{
		NameSet: input.Name.Set,
		Name:    patchStringValue(input.Name),
		SlugSet: input.Slug.Set,
		Slug:    patchStringValue(input.Slug),
		ID:      parsedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Genre{}, domain.ErrGenreNotFound
		}
		return domain.Genre{}, mapCatalogWriteError(err)
	}
	return domain.Genre{ID: row.ID, Name: row.Name, Slug: row.Slug}, nil
}

func (r *CatalogRepository) UpdatePerson(
	ctx context.Context,
	personID string,
	input application.UpdatePersonInput,
) (domain.Person, error) {
	parsedID, err := parseUUID(personID)
	if err != nil {
		return domain.Person{}, domain.ErrPersonNotFound
	}
	row, err := r.queries.UpdateCatalogPerson(ctx, db.UpdateCatalogPersonParams{
		NameSet:            input.Name.Set,
		Name:               patchStringValue(input.Name),
		BiographySet:       input.Biography.Set,
		Biography:          patchStringValue(input.Biography),
		ProfileImageUrlSet: input.ProfileImageURL.Set,
		ProfileImageUrl:    nullableText(input.ProfileImageURL.Value),
		ID:                 parsedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Person{}, domain.ErrPersonNotFound
		}
		return domain.Person{}, mapCatalogWriteError(err)
	}
	return domain.Person{
		ID:              row.ID,
		Name:            row.Name,
		Biography:       row.Biography,
		ProfileImageURL: nullableString(row.ProfileImageUrl),
	}, nil
}

func (r *CatalogRepository) UpdateSeason(
	ctx context.Context,
	seasonID string,
	input application.UpdateSeasonInput,
) (domain.Season, error) {
	parsedID, err := parseUUID(seasonID)
	if err != nil {
		return domain.Season{}, domain.ErrSeasonNotFound
	}
	row, err := r.queries.UpdateCatalogSeason(ctx, db.UpdateCatalogSeasonParams{
		SeasonNumberSet: input.SeasonNumber.Set,
		SeasonNumber:    patchInt32Value(input.SeasonNumber),
		NameSet:         input.Name.Set,
		Name:            patchStringValue(input.Name),
		ReleaseDateSet:  input.ReleaseDate.Set,
		ReleaseDate:     nullableDateParam(input.ReleaseDate.Value),
		ArchivedSet:     input.Archived.Set,
		Archived:        patchBoolValue(input.Archived),
		ID:              parsedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Season{}, domain.ErrSeasonNotFound
		}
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
		Archived:     row.ArchivedAt.Valid,
	}, nil
}

func (r *CatalogRepository) UpdateEpisode(
	ctx context.Context,
	episodeID string,
	input application.UpdateEpisodeInput,
) (domain.Episode, error) {
	parsedID, err := parseUUID(episodeID)
	if err != nil {
		return domain.Episode{}, domain.ErrEpisodeNotFound
	}
	row, err := r.queries.UpdateCatalogEpisode(ctx, db.UpdateCatalogEpisodeParams{
		EpisodeNumberSet:  input.EpisodeNumber.Set,
		EpisodeNumber:     patchInt32Value(input.EpisodeNumber),
		TitleSet:          input.Title.Set,
		Title:             patchStringValue(input.Title),
		DescriptionSet:    input.Description.Set,
		Description:       patchStringValue(input.Description),
		ReleaseDateSet:    input.ReleaseDate.Set,
		ReleaseDate:       nullableDateParam(input.ReleaseDate.Value),
		RuntimeMinutesSet: input.RuntimeMinutes.Set,
		RuntimeMinutes:    nullableInt32(input.RuntimeMinutes.Value),
		VideoUrlSet:       input.VideoURL.Set,
		VideoUrl:          nullableText(input.VideoURL.Value),
		ArchivedSet:       input.Archived.Set,
		Archived:          patchBoolValue(input.Archived),
		ID:                parsedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Episode{}, domain.ErrEpisodeNotFound
		}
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
		VideoURL:       nullableString(row.VideoUrl),
		CreatedAt:      row.CreatedAt.Time,
		UpdatedAt:      row.UpdatedAt.Time,
		Archived:       row.ArchivedAt.Valid,
	}, nil
}

func (r *CatalogRepository) ArchiveTitle(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.ErrTitleNotFound
	}
	rows, err := r.queries.ArchiveCatalogTitle(ctx, parsedID)
	return mapArchiveResult(rows, err, domain.ErrTitleNotFound)
}

func (r *CatalogRepository) ArchiveSeason(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.ErrSeasonNotFound
	}
	rows, err := r.queries.ArchiveCatalogSeason(ctx, parsedID)
	return mapArchiveResult(rows, err, domain.ErrSeasonNotFound)
}

func (r *CatalogRepository) ArchiveEpisode(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.ErrEpisodeNotFound
	}
	rows, err := r.queries.ArchiveCatalogEpisode(ctx, parsedID)
	return mapArchiveResult(rows, err, domain.ErrEpisodeNotFound)
}

func (r *CatalogRepository) DeleteGenre(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.ErrGenreNotFound
	}
	rows, err := r.queries.DeleteCatalogGenre(ctx, parsedID)
	if err != nil {
		return mapCatalogDeleteError(err)
	}
	if rows > 0 {
		return nil
	}
	if _, err := r.queries.GetCatalogGenreByID(ctx, parsedID); errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrGenreNotFound
	} else if err != nil {
		return fmt.Errorf("check catalog genre before delete: %w", err)
	}
	return domain.ErrConflict
}

func (r *CatalogRepository) DeletePerson(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.ErrPersonNotFound
	}
	rows, err := r.queries.DeleteCatalogPerson(ctx, parsedID)
	if err != nil {
		return mapCatalogDeleteError(err)
	}
	if rows > 0 {
		return nil
	}
	if _, err := r.queries.GetCatalogPersonByID(ctx, parsedID); errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrPersonNotFound
	} else if err != nil {
		return fmt.Errorf("check catalog person before delete: %w", err)
	}
	return domain.ErrConflict
}

func parseCatalogIDs(field application.PatchField[[]string]) ([]pgtype.UUID, error) {
	if !field.Set {
		return nil, nil
	}
	if field.Value == nil {
		return nil, domain.ErrInvalidInput
	}
	ids := make([]pgtype.UUID, 0, len(*field.Value))
	for _, id := range *field.Value {
		parsedID, err := parseUUID(id)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		ids = append(ids, parsedID)
	}
	return ids, nil
}

func parseCastPersonIDs(field application.PatchField[[]application.CreateCastInput]) ([]pgtype.UUID, error) {
	if !field.Set {
		return nil, nil
	}
	if field.Value == nil {
		return nil, domain.ErrInvalidInput
	}
	ids := make([]pgtype.UUID, 0, len(*field.Value))
	for _, member := range *field.Value {
		parsedID, err := parseUUID(member.PersonID)
		if err != nil {
			return nil, domain.ErrInvalidInput
		}
		ids = append(ids, parsedID)
	}
	return ids, nil
}

func patchStringValue(field application.PatchField[string]) string {
	if field.Value == nil {
		return ""
	}
	return *field.Value
}

func patchInt32Value(field application.PatchField[int32]) int32 {
	if field.Value == nil {
		return 0
	}
	return *field.Value
}

func patchBoolValue(field application.PatchField[bool]) bool {
	return field.Value != nil && *field.Value
}

func mapArchiveResult(rows int64, err error, notFound error) error {
	if err != nil {
		return mapCatalogWriteError(err)
	}
	if rows == 0 {
		return notFound
	}
	return nil
}

func mapCatalogDeleteError(err error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == "23503" {
		return domain.ErrConflict
	}
	return mapCatalogWriteError(err)
}

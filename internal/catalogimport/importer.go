package catalogimport

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Result struct {
	Genres                   int
	GenresMappedToExistingID int
	GenreMappings            []IDMapping
	People                   int
	Titles                   int
	TitleGenres              int
	Credits                  int
	Seasons                  int
	Episodes                 int
	Images                   int
	ImagePlaceholdersSkipped int
	Videos                   int
	VideoPlaceholdersSkipped int
}

type IDMapping struct {
	Name string
	Key  string
	ID   string
}

func Import(ctx context.Context, pool *pgxpool.Pool, workbook Workbook, apply bool) (Result, error) {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return Result{}, fmt.Errorf("begin catalog import transaction: %w", err)
	}
	defer tx.Rollback(ctx)

	result := Result{
		ImagePlaceholdersSkipped: workbook.ImagePlaceholders,
		VideoPlaceholdersSkipped: workbook.VideoPlaceholders,
	}

	genreIDs, mappings, err := importGenres(ctx, tx, workbook.Genres)
	if err != nil {
		return Result{}, err
	}
	result.Genres = len(workbook.Genres)
	result.GenreMappings = mappings
	result.GenresMappedToExistingID = len(mappings)

	personIDs, err := importPeople(ctx, tx, workbook.People)
	if err != nil {
		return Result{}, err
	}
	result.People = len(workbook.People)

	titleIDs, err := importTitles(ctx, tx, workbook.Titles)
	if err != nil {
		return Result{}, err
	}
	result.Titles = len(workbook.Titles)

	if err := importTitleGenres(ctx, tx, workbook.TitleGenres, titleIDs, genreIDs); err != nil {
		return Result{}, err
	}
	result.TitleGenres = len(workbook.TitleGenres)

	if err := importCredits(ctx, tx, workbook.Credits, titleIDs, personIDs); err != nil {
		return Result{}, err
	}
	result.Credits = len(workbook.Credits)

	seasonIDs, err := importSeasons(ctx, tx, workbook.Seasons, titleIDs)
	if err != nil {
		return Result{}, err
	}
	result.Seasons = len(workbook.Seasons)

	episodeIDs, err := importEpisodes(ctx, tx, workbook.Episodes, seasonIDs)
	if err != nil {
		return Result{}, err
	}
	result.Episodes = len(workbook.Episodes)

	images, err := importImages(ctx, tx, workbook.Images, titleIDs, personIDs, seasonIDs, episodeIDs)
	if err != nil {
		return Result{}, err
	}
	result.Images = images

	videos, err := importVideos(ctx, tx, workbook.Videos, titleIDs, episodeIDs)
	if err != nil {
		return Result{}, err
	}
	result.Videos = videos

	if !apply {
		if err := tx.Rollback(ctx); err != nil && !errors.Is(err, pgx.ErrTxClosed) {
			return Result{}, fmt.Errorf("roll back catalog import dry run: %w", err)
		}
		return result, nil
	}
	if err := tx.Commit(ctx); err != nil {
		return Result{}, fmt.Errorf("commit catalog import: %w", err)
	}
	return result, nil
}

func importGenres(ctx context.Context, tx pgx.Tx, genres []Genre) (map[string]string, []IDMapping, error) {
	ids := make(map[string]string, len(genres))
	mappings := make([]IDMapping, 0)
	for _, genre := range genres {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO genres (id, name, slug)
			VALUES ($1::uuid, $2, $3)
			ON CONFLICT (slug) DO UPDATE SET slug = EXCLUDED.slug
			RETURNING id::text
		`, genre.Key, genre.Name, genre.Slug).Scan(&id)
		if err != nil {
			return nil, nil, fmt.Errorf("import genre %q: %w", genre.Name, err)
		}
		ids[genre.Key] = id
		if id != genre.Key {
			mappings = append(mappings, IDMapping{Name: genre.Name, Key: genre.Key, ID: id})
		}
	}
	return ids, mappings, nil
}

func importPeople(ctx context.Context, tx pgx.Tx, people []Person) (map[string]string, error) {
	ids := make(map[string]string, len(people))
	for _, person := range people {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO people (id, name, biography)
			VALUES ($1::uuid, $2, $3)
			ON CONFLICT (id) DO UPDATE
			SET name = EXCLUDED.name,
			    biography = EXCLUDED.biography,
			    updated_at = NOW()
			WHERE people.name = EXCLUDED.name
			RETURNING id::text
		`, person.Key, person.Name, person.Biography).Scan(&id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("person key %s already belongs to a different person", person.Key)
			}
			return nil, fmt.Errorf("import person %q: %w", person.Name, err)
		}
		ids[person.Key] = id
	}
	return ids, nil
}

func importTitles(ctx context.Context, tx pgx.Tx, titles []Title) (map[string]string, error) {
	ids := make(map[string]string, len(titles))
	for _, title := range titles {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO titles (id, type, title, description, release_date, runtime_minutes, maturity_rating)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7)
			ON CONFLICT (id) DO UPDATE
			SET type = EXCLUDED.type,
			    title = EXCLUDED.title,
			    description = EXCLUDED.description,
			    release_date = EXCLUDED.release_date,
			    runtime_minutes = EXCLUDED.runtime_minutes,
			    maturity_rating = EXCLUDED.maturity_rating,
			    updated_at = NOW()
			WHERE titles.title = EXCLUDED.title AND titles.type = EXCLUDED.type
			RETURNING id::text
		`, title.Key, title.Type, title.Title, title.Description, title.ReleaseDate, nullableInt32(title.RuntimeMinutes), nullableString(title.MaturityRating)).Scan(&id)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return nil, fmt.Errorf("title key %s already belongs to a different title", title.Key)
			}
			return nil, fmt.Errorf("import title %q: %w", title.Title, err)
		}
		ids[title.Key] = id
	}
	return ids, nil
}

func importTitleGenres(ctx context.Context, tx pgx.Tx, links []TitleGenre, titleIDs, genreIDs map[string]string) error {
	for _, link := range links {
		if _, err := tx.Exec(ctx, `
			INSERT INTO title_genres (title_id, genre_id)
			VALUES ($1::uuid, $2::uuid)
			ON CONFLICT DO NOTHING
		`, titleIDs[link.TitleKey], genreIDs[link.GenreKey]); err != nil {
			return fmt.Errorf("import genre link for title key %s: %w", link.TitleKey, err)
		}
	}
	return nil
}

func importCredits(ctx context.Context, tx pgx.Tx, credits []Credit, titleIDs, personIDs map[string]string) error {
	for _, credit := range credits {
		if _, err := tx.Exec(ctx, `
			INSERT INTO title_cast (title_id, person_id, role, character_name, billing_order)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5)
			ON CONFLICT (title_id, person_id, role) DO UPDATE
			SET character_name = EXCLUDED.character_name,
			    billing_order = EXCLUDED.billing_order
		`, titleIDs[credit.TitleKey], personIDs[credit.PersonKey], credit.Role, nullableString(credit.CharacterName), credit.BillingOrder); err != nil {
			return fmt.Errorf("import credit for title key %s and person key %s: %w", credit.TitleKey, credit.PersonKey, err)
		}
	}
	return nil
}

func importSeasons(ctx context.Context, tx pgx.Tx, seasons []Season, titleIDs map[string]string) (map[string]string, error) {
	ids := make(map[string]string, len(seasons))
	for _, season := range seasons {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO seasons (id, title_id, season_number, name, release_date)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5)
			ON CONFLICT (title_id, season_number) DO UPDATE
			SET name = EXCLUDED.name,
			    release_date = EXCLUDED.release_date,
			    updated_at = NOW()
			RETURNING id::text
		`, season.Key, titleIDs[season.SeriesKey], season.SeasonNumber, season.Name, nullableDate(season.ReleaseDate)).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("import season %q: %w", season.Name, err)
		}
		ids[season.Key] = id
	}
	return ids, nil
}

func importEpisodes(ctx context.Context, tx pgx.Tx, episodes []Episode, seasonIDs map[string]string) (map[string]string, error) {
	ids := make(map[string]string, len(episodes))
	for _, episode := range episodes {
		var id string
		err := tx.QueryRow(ctx, `
			INSERT INTO episodes (id, season_id, episode_number, title, description, release_date, runtime_minutes)
			VALUES ($1::uuid, $2::uuid, $3, $4, $5, $6, $7)
			ON CONFLICT (season_id, episode_number) DO UPDATE
			SET title = EXCLUDED.title,
			    description = EXCLUDED.description,
			    release_date = EXCLUDED.release_date,
			    runtime_minutes = EXCLUDED.runtime_minutes,
			    updated_at = NOW()
			RETURNING id::text
		`, episode.Key, seasonIDs[episode.SeasonKey], episode.EpisodeNumber, episode.Title, episode.Description, nullableDate(episode.ReleaseDate), nullableInt32(episode.RuntimeMinutes)).Scan(&id)
		if err != nil {
			return nil, fmt.Errorf("import episode %q: %w", episode.Title, err)
		}
		ids[episode.Key] = id
	}
	return ids, nil
}

func importImages(ctx context.Context, tx pgx.Tx, images []Image, titleIDs, personIDs, seasonIDs, episodeIDs map[string]string) (int, error) {
	imported := 0
	for _, image := range images {
		ownerColumn, ownerID, err := imageOwnerID(image, titleIDs, personIDs, seasonIDs, episodeIDs)
		if err != nil {
			return 0, err
		}
		lookup := fmt.Sprintf("SELECT id::text FROM catalog_images WHERE %s = $1::uuid AND image_type = $2 AND url = $3", ownerColumn)
		var existingID string
		err = tx.QueryRow(ctx, lookup, ownerID, image.ImageType, image.URL).Scan(&existingID)
		if err == nil {
			continue
		}
		if !errors.Is(err, pgx.ErrNoRows) {
			return 0, fmt.Errorf("check existing %s image: %w", image.OwnerType, err)
		}
		if image.IsPrimary {
			primaryLookup := fmt.Sprintf("SELECT id::text FROM catalog_images WHERE %s = $1::uuid AND image_type = $2 AND is_primary", ownerColumn)
			if err := tx.QueryRow(ctx, primaryLookup, ownerID, image.ImageType).Scan(&existingID); err == nil {
				return 0, fmt.Errorf("%s %s already has a different primary %s image", image.OwnerType, image.OwnerKey, image.ImageType)
			} else if !errors.Is(err, pgx.ErrNoRows) {
				return 0, fmt.Errorf("check primary %s image: %w", image.OwnerType, err)
			}
		}
		insert := fmt.Sprintf(`
			INSERT INTO catalog_images (%s, image_type, url, alt_text, attribution, source_url, license, sort_order, is_primary)
			VALUES ($1::uuid, $2, $3, $4, $5, $6, $7, $8, $9)
		`, ownerColumn)
		if _, err := tx.Exec(ctx, insert, ownerID, image.ImageType, image.URL, image.AltText, image.Attribution, image.SourceURL, image.License, image.SortOrder, image.IsPrimary); err != nil {
			return 0, fmt.Errorf("import %s image for owner key %s: %w", image.OwnerType, image.OwnerKey, err)
		}
		imported++
	}
	return imported, nil
}

func importVideos(ctx context.Context, tx pgx.Tx, videos []Video, titleIDs, episodeIDs map[string]string) (int, error) {
	for _, video := range videos {
		var query string
		var id string
		switch video.OwnerType {
		case "movie":
			query = `UPDATE titles SET video_url = $2, updated_at = NOW() WHERE id = $1::uuid AND type = 'movie' RETURNING id::text`
			id = titleIDs[video.OwnerKey]
		case "episode":
			query = `UPDATE episodes SET video_url = $2, updated_at = NOW() WHERE id = $1::uuid RETURNING id::text`
			id = episodeIDs[video.OwnerKey]
		default:
			return 0, fmt.Errorf("unsupported video owner type %q", video.OwnerType)
		}
		var updatedID string
		if err := tx.QueryRow(ctx, query, id, video.URL).Scan(&updatedID); err != nil {
			if errors.Is(err, pgx.ErrNoRows) {
				return 0, fmt.Errorf("video owner key %s was not found in the target database", video.OwnerKey)
			}
			return 0, fmt.Errorf("import video URL for %s key %s: %w", video.OwnerType, video.OwnerKey, err)
		}
	}
	return len(videos), nil
}

func imageOwnerID(image Image, titleIDs, personIDs, seasonIDs, episodeIDs map[string]string) (string, string, error) {
	switch image.OwnerType {
	case "title":
		return "title_id", titleIDs[image.OwnerKey], nil
	case "person":
		return "person_id", personIDs[image.OwnerKey], nil
	case "season":
		return "season_id", seasonIDs[image.OwnerKey], nil
	case "episode":
		return "episode_id", episodeIDs[image.OwnerKey], nil
	default:
		return "", "", fmt.Errorf("unsupported image owner type %q", image.OwnerType)
	}
}

func nullableInt32(value *int32) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableString(value *string) any {
	if value == nil {
		return nil
	}
	return *value
}

func nullableDate(value *time.Time) any {
	if value == nil {
		return nil
	}
	return *value
}

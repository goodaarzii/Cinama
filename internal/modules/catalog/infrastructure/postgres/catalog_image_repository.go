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

func (r *CatalogRepository) ListImages(ctx context.Context, ownerType domain.ImageOwnerType, ownerID string) ([]domain.CatalogImage, error) {
	parsedOwnerID, err := parseUUID(ownerID)
	if err != nil {
		return nil, domain.ErrImageOwnerNotFound
	}
	args := db.CatalogImageOwnerVisibleParams{OwnerType: string(ownerType), OwnerID: parsedOwnerID}
	visible, err := r.queries.CatalogImageOwnerVisible(ctx, args)
	if err != nil {
		return nil, fmt.Errorf("check catalog image owner: %w", err)
	}
	if !visible {
		return nil, domain.ErrImageOwnerNotFound
	}
	rows, err := r.queries.ListCatalogImagesByOwner(ctx, db.ListCatalogImagesByOwnerParams{
		OwnerType: string(ownerType),
		OwnerID:   parsedOwnerID,
	})
	if err != nil {
		return nil, fmt.Errorf("list catalog images: %w", err)
	}
	images := make([]domain.CatalogImage, 0, len(rows))
	for _, row := range rows {
		images = append(images, domain.CatalogImage{
			ID:          row.ID,
			OwnerType:   ownerType,
			OwnerID:     ownerID,
			ImageType:   row.ImageType,
			URL:         row.Url,
			AltText:     row.AltText,
			Attribution: row.Attribution,
			SourceURL:   row.SourceUrl,
			License:     row.License,
			SortOrder:   row.SortOrder,
			IsPrimary:   row.IsPrimary,
			CreatedAt:   row.CreatedAt.Time,
			UpdatedAt:   row.UpdatedAt.Time,
		})
	}
	return images, nil
}

func (r *CatalogRepository) CreateImage(
	ctx context.Context,
	ownerType domain.ImageOwnerType,
	ownerID string,
	input application.CreateCatalogImageInput,
) (domain.CatalogImage, error) {
	parsedOwnerID, err := parseUUID(ownerID)
	if err != nil {
		return domain.CatalogImage{}, domain.ErrImageOwnerNotFound
	}
	visible, err := r.queries.CatalogImageOwnerVisible(ctx, db.CatalogImageOwnerVisibleParams{
		OwnerType: string(ownerType),
		OwnerID:   parsedOwnerID,
	})
	if err != nil {
		return domain.CatalogImage{}, fmt.Errorf("check catalog image owner before create: %w", err)
	}
	if !visible {
		return domain.CatalogImage{}, domain.ErrImageOwnerNotFound
	}
	row, err := r.queries.CreateCatalogImage(ctx, db.CreateCatalogImageParams{
		OwnerType:   string(ownerType),
		OwnerID:     parsedOwnerID,
		ImageType:   input.ImageType,
		Url:         input.URL,
		AltText:     input.AltText,
		Attribution: input.Attribution,
		SourceUrl:   input.SourceURL,
		License:     input.License,
		SortOrder:   input.SortOrder,
		IsPrimary:   input.IsPrimary,
	})
	if err != nil {
		return domain.CatalogImage{}, mapCatalogWriteError(err)
	}
	return domain.CatalogImage{
		ID:          row.ID,
		OwnerType:   ownerType,
		OwnerID:     ownerID,
		ImageType:   row.ImageType,
		URL:         row.Url,
		AltText:     row.AltText,
		Attribution: row.Attribution,
		SourceURL:   row.SourceUrl,
		License:     row.License,
		SortOrder:   row.SortOrder,
		IsPrimary:   row.IsPrimary,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func (r *CatalogRepository) UpdateImage(ctx context.Context, id string, input application.UpdateCatalogImageInput) (domain.CatalogImage, error) {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.CatalogImage{}, domain.ErrImageNotFound
	}
	row, err := r.queries.UpdateCatalogImage(ctx, db.UpdateCatalogImageParams{
		UrlSet:         input.URL.Set,
		Url:            patchStringValue(input.URL),
		AltTextSet:     input.AltText.Set,
		AltText:        patchStringValue(input.AltText),
		AttributionSet: input.Attribution.Set,
		Attribution:    patchStringValue(input.Attribution),
		SourceUrlSet:   input.SourceURL.Set,
		SourceUrl:      patchStringValue(input.SourceURL),
		LicenseSet:     input.License.Set,
		License:        patchStringValue(input.License),
		SortOrderSet:   input.SortOrder.Set,
		SortOrder:      patchInt32Value(input.SortOrder),
		IsPrimarySet:   input.IsPrimary.Set,
		IsPrimary:      patchBoolValue(input.IsPrimary),
		ID:             parsedID,
	})
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.CatalogImage{}, domain.ErrImageNotFound
		}
		return domain.CatalogImage{}, mapCatalogWriteError(err)
	}
	return domain.CatalogImage{
		ID:          row.ID,
		OwnerType:   domain.ImageOwnerType(row.OwnerType),
		OwnerID:     row.OwnerID,
		ImageType:   row.ImageType,
		URL:         row.Url,
		AltText:     row.AltText,
		Attribution: row.Attribution,
		SourceURL:   row.SourceUrl,
		License:     row.License,
		SortOrder:   row.SortOrder,
		IsPrimary:   row.IsPrimary,
		CreatedAt:   row.CreatedAt.Time,
		UpdatedAt:   row.UpdatedAt.Time,
	}, nil
}

func (r *CatalogRepository) DeleteImage(ctx context.Context, id string) error {
	parsedID, err := parseUUID(id)
	if err != nil {
		return domain.ErrImageNotFound
	}
	rows, err := r.queries.DeleteCatalogImage(ctx, parsedID)
	if err != nil {
		return fmt.Errorf("delete catalog image: %w", err)
	}
	if rows == 0 {
		return domain.ErrImageNotFound
	}
	return nil
}

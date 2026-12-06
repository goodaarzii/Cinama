package application

import (
	"context"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type PatchField[T any] struct {
	Set   bool
	Value *T
}

type UpdateTitleInput struct {
	Title          PatchField[string]
	Description    PatchField[string]
	ReleaseDate    PatchField[time.Time]
	RuntimeMinutes PatchField[int32]
	MaturityRating PatchField[string]
	PosterURL      PatchField[string]
	BackdropURL    PatchField[string]
	VideoURL       PatchField[string]
	GenreIDs       PatchField[[]string]
	Cast           PatchField[[]CreateCastInput]
	Archived       PatchField[bool]
}

type UpdateGenreInput struct {
	Name PatchField[string]
	Slug PatchField[string]
}

type UpdatePersonInput struct {
	Name            PatchField[string]
	Biography       PatchField[string]
	ProfileImageURL PatchField[string]
}

type UpdateSeasonInput struct {
	SeasonNumber PatchField[int32]
	Name         PatchField[string]
	ReleaseDate  PatchField[time.Time]
	Archived     PatchField[bool]
}

type UpdateEpisodeInput struct {
	EpisodeNumber  PatchField[int32]
	Title          PatchField[string]
	Description    PatchField[string]
	ReleaseDate    PatchField[time.Time]
	RuntimeMinutes PatchField[int32]
	VideoURL       PatchField[string]
	Archived       PatchField[bool]
}

type CatalogAdminWriter interface {
	UpdateTitle(context.Context, string, UpdateTitleInput) (domain.Title, error)
	UpdateGenre(context.Context, string, UpdateGenreInput) (domain.Genre, error)
	UpdatePerson(context.Context, string, UpdatePersonInput) (domain.Person, error)
	UpdateSeason(context.Context, string, UpdateSeasonInput) (domain.Season, error)
	UpdateEpisode(context.Context, string, UpdateEpisodeInput) (domain.Episode, error)
	ArchiveTitle(context.Context, string) error
	ArchiveSeason(context.Context, string) error
	ArchiveEpisode(context.Context, string) error
	DeleteGenre(context.Context, string) error
	DeletePerson(context.Context, string) error
}

type UpdateTitleUseCase struct{ catalog CatalogAdminWriter }

func NewUpdateTitleUseCase(catalog CatalogAdminWriter) *UpdateTitleUseCase {
	return &UpdateTitleUseCase{catalog: catalog}
}

func (uc *UpdateTitleUseCase) Execute(ctx context.Context, id string, input UpdateTitleInput) (domain.Title, error) {
	input, err := normalizeTitlePatch(input)
	if err != nil {
		return domain.Title{}, err
	}
	return uc.catalog.UpdateTitle(ctx, id, input)
}

type UpdateGenreUseCase struct{ catalog CatalogAdminWriter }

func NewUpdateGenreUseCase(catalog CatalogAdminWriter) *UpdateGenreUseCase {
	return &UpdateGenreUseCase{catalog: catalog}
}

func (uc *UpdateGenreUseCase) Execute(ctx context.Context, id string, input UpdateGenreInput) (domain.Genre, error) {
	if !input.Name.Set && !input.Slug.Set {
		return domain.Genre{}, domain.ErrInvalidInput
	}
	var err error
	input.Name, err = normalizeRequiredPatchText(input.Name, 80)
	if err != nil {
		return domain.Genre{}, err
	}
	if input.Slug.Set {
		if input.Slug.Value == nil {
			return domain.Genre{}, domain.ErrInvalidInput
		}
		slug := strings.ToLower(strings.TrimSpace(*input.Slug.Value))
		if !validSlug(slug) {
			return domain.Genre{}, domain.ErrInvalidInput
		}
		input.Slug.Value = &slug
	}
	return uc.catalog.UpdateGenre(ctx, id, input)
}

type UpdatePersonUseCase struct{ catalog CatalogAdminWriter }

func NewUpdatePersonUseCase(catalog CatalogAdminWriter) *UpdatePersonUseCase {
	return &UpdatePersonUseCase{catalog: catalog}
}

func (uc *UpdatePersonUseCase) Execute(ctx context.Context, id string, input UpdatePersonInput) (domain.Person, error) {
	if !input.Name.Set && !input.Biography.Set && !input.ProfileImageURL.Set {
		return domain.Person{}, domain.ErrInvalidInput
	}
	var err error
	input.Name, err = normalizeRequiredPatchText(input.Name, 255)
	if err != nil {
		return domain.Person{}, err
	}
	if input.Biography.Set {
		if input.Biography.Value == nil || !utf8.ValidString(*input.Biography.Value) {
			return domain.Person{}, domain.ErrInvalidInput
		}
		biography := strings.TrimSpace(*input.Biography.Value)
		input.Biography.Value = &biography
	}
	input.ProfileImageURL, err = normalizeURLPatch(input.ProfileImageURL)
	if err != nil {
		return domain.Person{}, err
	}
	return uc.catalog.UpdatePerson(ctx, id, input)
}

type UpdateSeasonUseCase struct{ catalog CatalogAdminWriter }

func NewUpdateSeasonUseCase(catalog CatalogAdminWriter) *UpdateSeasonUseCase {
	return &UpdateSeasonUseCase{catalog: catalog}
}

func (uc *UpdateSeasonUseCase) Execute(ctx context.Context, id string, input UpdateSeasonInput) (domain.Season, error) {
	if !input.SeasonNumber.Set && !input.Name.Set && !input.ReleaseDate.Set && !input.Archived.Set {
		return domain.Season{}, domain.ErrInvalidInput
	}
	if input.SeasonNumber.Set && (input.SeasonNumber.Value == nil || *input.SeasonNumber.Value < 1) {
		return domain.Season{}, domain.ErrInvalidInput
	}
	var err error
	input.Name, err = normalizeRequiredPatchText(input.Name, 255)
	if err != nil {
		return domain.Season{}, err
	}
	if input.ReleaseDate.Set && input.ReleaseDate.Value != nil && input.ReleaseDate.Value.IsZero() {
		return domain.Season{}, domain.ErrInvalidInput
	}
	if err := validateArchivedPatch(input.Archived); err != nil {
		return domain.Season{}, err
	}
	return uc.catalog.UpdateSeason(ctx, id, input)
}

type UpdateEpisodeUseCase struct{ catalog CatalogAdminWriter }

func NewUpdateEpisodeUseCase(catalog CatalogAdminWriter) *UpdateEpisodeUseCase {
	return &UpdateEpisodeUseCase{catalog: catalog}
}

func (uc *UpdateEpisodeUseCase) Execute(ctx context.Context, id string, input UpdateEpisodeInput) (domain.Episode, error) {
	if !input.EpisodeNumber.Set && !input.Title.Set && !input.Description.Set && !input.ReleaseDate.Set &&
		!input.RuntimeMinutes.Set && !input.VideoURL.Set && !input.Archived.Set {
		return domain.Episode{}, domain.ErrInvalidInput
	}
	if input.EpisodeNumber.Set && (input.EpisodeNumber.Value == nil || *input.EpisodeNumber.Value < 1) {
		return domain.Episode{}, domain.ErrInvalidInput
	}
	var err error
	input.Title, err = normalizeRequiredPatchText(input.Title, 255)
	if err != nil {
		return domain.Episode{}, err
	}
	if input.Description.Set {
		if input.Description.Value == nil || !utf8.ValidString(*input.Description.Value) {
			return domain.Episode{}, domain.ErrInvalidInput
		}
		description := strings.TrimSpace(*input.Description.Value)
		input.Description.Value = &description
	}
	if input.ReleaseDate.Set && input.ReleaseDate.Value != nil && input.ReleaseDate.Value.IsZero() {
		return domain.Episode{}, domain.ErrInvalidInput
	}
	if input.RuntimeMinutes.Set && !validRuntime(input.RuntimeMinutes.Value) {
		return domain.Episode{}, domain.ErrInvalidInput
	}
	input.VideoURL, err = normalizeURLPatch(input.VideoURL)
	if err != nil {
		return domain.Episode{}, err
	}
	if err := validateArchivedPatch(input.Archived); err != nil {
		return domain.Episode{}, err
	}
	return uc.catalog.UpdateEpisode(ctx, id, input)
}

type DeleteTitleUseCase struct{ catalog CatalogAdminWriter }

func NewDeleteTitleUseCase(catalog CatalogAdminWriter) *DeleteTitleUseCase {
	return &DeleteTitleUseCase{catalog: catalog}
}

func (uc *DeleteTitleUseCase) Execute(ctx context.Context, id string) error {
	return uc.catalog.ArchiveTitle(ctx, id)
}

type DeleteSeasonUseCase struct{ catalog CatalogAdminWriter }

func NewDeleteSeasonUseCase(catalog CatalogAdminWriter) *DeleteSeasonUseCase {
	return &DeleteSeasonUseCase{catalog: catalog}
}

func (uc *DeleteSeasonUseCase) Execute(ctx context.Context, id string) error {
	return uc.catalog.ArchiveSeason(ctx, id)
}

type DeleteEpisodeUseCase struct{ catalog CatalogAdminWriter }

func NewDeleteEpisodeUseCase(catalog CatalogAdminWriter) *DeleteEpisodeUseCase {
	return &DeleteEpisodeUseCase{catalog: catalog}
}

func (uc *DeleteEpisodeUseCase) Execute(ctx context.Context, id string) error {
	return uc.catalog.ArchiveEpisode(ctx, id)
}

type DeleteGenreUseCase struct{ catalog CatalogAdminWriter }

func NewDeleteGenreUseCase(catalog CatalogAdminWriter) *DeleteGenreUseCase {
	return &DeleteGenreUseCase{catalog: catalog}
}

func (uc *DeleteGenreUseCase) Execute(ctx context.Context, id string) error {
	return uc.catalog.DeleteGenre(ctx, id)
}

type DeletePersonUseCase struct{ catalog CatalogAdminWriter }

func NewDeletePersonUseCase(catalog CatalogAdminWriter) *DeletePersonUseCase {
	return &DeletePersonUseCase{catalog: catalog}
}

func (uc *DeletePersonUseCase) Execute(ctx context.Context, id string) error {
	return uc.catalog.DeletePerson(ctx, id)
}

func normalizeTitlePatch(input UpdateTitleInput) (UpdateTitleInput, error) {
	if !input.Title.Set && !input.Description.Set && !input.ReleaseDate.Set && !input.RuntimeMinutes.Set &&
		!input.MaturityRating.Set && !input.PosterURL.Set && !input.BackdropURL.Set && !input.VideoURL.Set && !input.GenreIDs.Set &&
		!input.Cast.Set && !input.Archived.Set {
		return UpdateTitleInput{}, domain.ErrInvalidInput
	}
	var err error
	input.Title, err = normalizeRequiredPatchText(input.Title, 255)
	if err != nil {
		return UpdateTitleInput{}, err
	}
	if input.Description.Set {
		if input.Description.Value == nil || !utf8.ValidString(*input.Description.Value) {
			return UpdateTitleInput{}, domain.ErrInvalidInput
		}
		description := strings.TrimSpace(*input.Description.Value)
		input.Description.Value = &description
	}
	if input.ReleaseDate.Set && (input.ReleaseDate.Value == nil || input.ReleaseDate.Value.IsZero()) {
		return UpdateTitleInput{}, domain.ErrInvalidInput
	}
	if input.RuntimeMinutes.Set && !validRuntime(input.RuntimeMinutes.Value) {
		return UpdateTitleInput{}, domain.ErrInvalidInput
	}
	input.MaturityRating, err = normalizeOptionalPatchText(input.MaturityRating, 20)
	if err != nil {
		return UpdateTitleInput{}, err
	}
	input.PosterURL, err = normalizeURLPatch(input.PosterURL)
	if err != nil {
		return UpdateTitleInput{}, err
	}
	input.BackdropURL, err = normalizeURLPatch(input.BackdropURL)
	if err != nil {
		return UpdateTitleInput{}, err
	}
	input.VideoURL, err = normalizeURLPatch(input.VideoURL)
	if err != nil {
		return UpdateTitleInput{}, err
	}
	if input.GenreIDs.Set {
		if input.GenreIDs.Value == nil || len(*input.GenreIDs.Value) > 50 {
			return UpdateTitleInput{}, domain.ErrInvalidInput
		}
		seen := make(map[string]struct{}, len(*input.GenreIDs.Value))
		for index, id := range *input.GenreIDs.Value {
			id = strings.ToLower(strings.TrimSpace(id))
			if id == "" {
				return UpdateTitleInput{}, domain.ErrInvalidInput
			}
			if _, exists := seen[id]; exists {
				return UpdateTitleInput{}, domain.ErrInvalidInput
			}
			seen[id] = struct{}{}
			(*input.GenreIDs.Value)[index] = id
		}
	}
	if input.Cast.Set {
		if input.Cast.Value == nil || len(*input.Cast.Value) > 100 {
			return UpdateTitleInput{}, domain.ErrInvalidInput
		}
		for index := range *input.Cast.Value {
			member := &(*input.Cast.Value)[index]
			member.PersonID = strings.TrimSpace(member.PersonID)
			member.Role = strings.TrimSpace(member.Role)
			if member.Role == "" {
				member.Role = "cast"
			}
			member.CharacterName = normalizeOptionalText(member.CharacterName)
			if member.PersonID == "" || !validText(member.Role, 32) || !validTextPointer(member.CharacterName, 255) || member.BillingOrder < 0 {
				return UpdateTitleInput{}, domain.ErrInvalidInput
			}
		}
	}
	if err := validateArchivedPatch(input.Archived); err != nil {
		return UpdateTitleInput{}, err
	}
	return input, nil
}

func normalizeRequiredPatchText(input PatchField[string], maxLength int) (PatchField[string], error) {
	if !input.Set {
		return input, nil
	}
	if input.Value == nil {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	value := strings.TrimSpace(*input.Value)
	if !validText(value, maxLength) {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	input.Value = &value
	return input, nil
}

func normalizeOptionalPatchText(input PatchField[string], maxLength int) (PatchField[string], error) {
	if !input.Set || input.Value == nil {
		return input, nil
	}
	input.Value = normalizeOptionalText(input.Value)
	if !validTextPointer(input.Value, maxLength) {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	return input, nil
}

func normalizeURLPatch(input PatchField[string]) (PatchField[string], error) {
	if !input.Set || input.Value == nil {
		return input, nil
	}
	var err error
	input.Value, err = normalizeURL(input.Value)
	if err != nil || !validOptionalURL(input.Value) {
		return PatchField[string]{}, domain.ErrInvalidInput
	}
	return input, nil
}

func validateArchivedPatch(input PatchField[bool]) error {
	if input.Set && input.Value == nil {
		return domain.ErrInvalidInput
	}
	return nil
}

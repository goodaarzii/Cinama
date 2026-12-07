package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type catalogAdminStub struct {
	titleInput   UpdateTitleInput
	personInput  UpdatePersonInput
	episodeInput UpdateEpisodeInput
	titleCalls   int
	personCalls  int
	episodeCalls int
}

func (s *catalogAdminStub) UpdateTitle(_ context.Context, id string, input UpdateTitleInput) (domain.Title, error) {
	s.titleCalls++
	s.titleInput = input
	return domain.Title{ID: id}, nil
}

func (*catalogAdminStub) UpdateGenre(context.Context, string, UpdateGenreInput) (domain.Genre, error) {
	return domain.Genre{}, nil
}

func (s *catalogAdminStub) UpdatePerson(_ context.Context, id string, input UpdatePersonInput) (domain.Person, error) {
	s.personCalls++
	s.personInput = input
	return domain.Person{ID: id}, nil
}

func (*catalogAdminStub) UpdateSeason(context.Context, string, UpdateSeasonInput) (domain.Season, error) {
	return domain.Season{}, nil
}

func (s *catalogAdminStub) UpdateEpisode(_ context.Context, id string, input UpdateEpisodeInput) (domain.Episode, error) {
	s.episodeCalls++
	s.episodeInput = input
	return domain.Episode{ID: id}, nil
}

func (*catalogAdminStub) ArchiveTitle(context.Context, string) error   { return nil }
func (*catalogAdminStub) ArchiveSeason(context.Context, string) error  { return nil }
func (*catalogAdminStub) ArchiveEpisode(context.Context, string) error { return nil }
func (*catalogAdminStub) DeleteGenre(context.Context, string) error    { return nil }
func (*catalogAdminStub) DeletePerson(context.Context, string) error   { return nil }

func TestUpdateTitleNormalizesPartialFieldsAndSupportsClear(t *testing.T) {
	repository := &catalogAdminStub{}
	useCase := NewUpdateTitleUseCase(repository)
	title := "  Arrival  "
	videoURL := " https://example.com/movie/master.m3u8 "
	genreIDs := []string{}
	cast := []CreateCastInput{}
	archived := false
	featured := true

	_, err := useCase.Execute(context.Background(), "title-id", UpdateTitleInput{
		Title:          PatchField[string]{Set: true, Value: &title},
		VideoURL:       PatchField[string]{Set: true, Value: &videoURL},
		MaturityRating: PatchField[string]{Set: true},
		GenreIDs:       PatchField[[]string]{Set: true, Value: &genreIDs},
		Cast:           PatchField[[]CreateCastInput]{Set: true, Value: &cast},
		Archived:       PatchField[bool]{Set: true, Value: &archived},
		IsFeatured:     PatchField[bool]{Set: true, Value: &featured},
	})
	if err != nil {
		t.Fatalf("UpdateTitle returned an error: %v", err)
	}
	if repository.titleCalls != 1 || repository.titleInput.Title.Value == nil || *repository.titleInput.Title.Value != "Arrival" {
		t.Fatalf("normalized title input = %+v, calls = %d", repository.titleInput, repository.titleCalls)
	}
	if repository.titleInput.VideoURL.Value == nil || *repository.titleInput.VideoURL.Value != "https://example.com/movie/master.m3u8" {
		t.Fatalf("normalized video URL = %v", repository.titleInput.VideoURL.Value)
	}
	if !repository.titleInput.MaturityRating.Set || repository.titleInput.MaturityRating.Value != nil {
		t.Fatalf("null maturity rating should request clearing: %+v", repository.titleInput.MaturityRating)
	}
	if !repository.titleInput.GenreIDs.Set || repository.titleInput.GenreIDs.Value == nil || len(*repository.titleInput.GenreIDs.Value) != 0 {
		t.Fatalf("empty genre list should be preserved to clear links: %+v", repository.titleInput.GenreIDs)
	}
	if !repository.titleInput.Cast.Set || repository.titleInput.Cast.Value == nil || len(*repository.titleInput.Cast.Value) != 0 {
		t.Fatalf("empty cast list should be preserved to clear links: %+v", repository.titleInput.Cast)
	}
	if !repository.titleInput.IsFeatured.Set || repository.titleInput.IsFeatured.Value == nil || !*repository.titleInput.IsFeatured.Value {
		t.Fatalf("featured flag should be preserved in title patch: %+v", repository.titleInput.IsFeatured)
	}
}

func TestUpdateTitleRejectsInvalidPatchBeforeRepository(t *testing.T) {
	repository := &catalogAdminStub{}
	useCase := NewUpdateTitleUseCase(repository)
	blank := "  "
	duplicateIDs := []string{"genre-id", " genre-id "}
	invalidVideoURL := "file://movie.m3u8"
	tests := []struct {
		name  string
		input UpdateTitleInput
	}{
		{name: "empty patch"},
		{name: "blank title", input: UpdateTitleInput{Title: PatchField[string]{Set: true, Value: &blank}}},
		{name: "duplicate genres", input: UpdateTitleInput{GenreIDs: PatchField[[]string]{Set: true, Value: &duplicateIDs}}},
		{name: "invalid video URL", input: UpdateTitleInput{VideoURL: PatchField[string]{Set: true, Value: &invalidVideoURL}}},
		{name: "null genre list", input: UpdateTitleInput{GenreIDs: PatchField[[]string]{Set: true}}},
		{name: "null archived state", input: UpdateTitleInput{Archived: PatchField[bool]{Set: true}}},
		{name: "null featured state", input: UpdateTitleInput{IsFeatured: PatchField[bool]{Set: true}}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			_, err := useCase.Execute(context.Background(), "title-id", test.input)
			if !errors.Is(err, domain.ErrInvalidInput) {
				t.Fatalf("error = %v, want %v", err, domain.ErrInvalidInput)
			}
		})
	}
	if repository.titleCalls != 0 {
		t.Fatalf("repository calls = %d, want zero for invalid input", repository.titleCalls)
	}
}

func TestUpdatePersonRejectsEmptyPatch(t *testing.T) {
	repository := &catalogAdminStub{}
	useCase := NewUpdatePersonUseCase(repository)
	if _, err := useCase.Execute(context.Background(), "person-id", UpdatePersonInput{}); !errors.Is(err, domain.ErrInvalidInput) {
		t.Fatalf("UpdatePerson error = %v, want %v", err, domain.ErrInvalidInput)
	}
	if repository.personCalls != 0 {
		t.Fatalf("repository calls = %d, want zero for empty patch", repository.personCalls)
	}
}

func TestUpdateEpisodeAllowsClearingNullableFields(t *testing.T) {
	repository := &catalogAdminStub{}
	useCase := NewUpdateEpisodeUseCase(repository)
	if _, err := useCase.Execute(context.Background(), "episode-id", UpdateEpisodeInput{
		ReleaseDate:    PatchField[time.Time]{Set: true},
		RuntimeMinutes: PatchField[int32]{Set: true},
	}); err != nil {
		t.Fatalf("UpdateEpisode returned an error: %v", err)
	}
	if repository.episodeCalls != 1 || repository.episodeInput.ReleaseDate.Value != nil || repository.episodeInput.RuntimeMinutes.Value != nil {
		t.Fatalf("episode clear patch = %+v, calls = %d", repository.episodeInput, repository.episodeCalls)
	}
}

func TestUpdateEpisodeNormalizesVideoURL(t *testing.T) {
	repository := &catalogAdminStub{}
	useCase := NewUpdateEpisodeUseCase(repository)
	videoURL := " https://example.com/episode/master.m3u8 "

	if _, err := useCase.Execute(context.Background(), "episode-id", UpdateEpisodeInput{
		VideoURL: PatchField[string]{Set: true, Value: &videoURL},
	}); err != nil {
		t.Fatalf("UpdateEpisode returned an error: %v", err)
	}
	if repository.episodeInput.VideoURL.Value == nil || *repository.episodeInput.VideoURL.Value != "https://example.com/episode/master.m3u8" {
		t.Fatalf("normalized episode video URL = %v", repository.episodeInput.VideoURL.Value)
	}
}

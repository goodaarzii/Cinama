package application

import (
	"context"
	"errors"
	"testing"

	"github.com/goodaarzii/Cinama/internal/modules/catalog/domain"
)

type featuredTitlesReaderStub struct {
	limit int32
	calls int
}

func (s *featuredTitlesReaderStub) ListFeaturedTitles(_ context.Context, limit int32) ([]domain.Title, error) {
	s.calls++
	s.limit = limit
	return nil, nil
}

func TestListFeaturedTitlesUsesDefaultLimit(t *testing.T) {
	reader := &featuredTitlesReaderStub{}
	useCase := NewListFeaturedTitlesUseCase(reader)
	if _, err := useCase.Execute(context.Background(), 0); err != nil {
		t.Fatalf("ListFeaturedTitles returned an error: %v", err)
	}
	if reader.calls != 1 || reader.limit != DefaultFeaturedTitlesLimit {
		t.Fatalf("reader calls = %d, limit = %d; want one call with %d", reader.calls, reader.limit, DefaultFeaturedTitlesLimit)
	}
}

func TestListFeaturedTitlesRejectsLimitsOutsideBounds(t *testing.T) {
	reader := &featuredTitlesReaderStub{}
	useCase := NewListFeaturedTitlesUseCase(reader)
	for _, limit := range []int32{-1, MaxFeaturedTitlesLimit + 1} {
		if _, err := useCase.Execute(context.Background(), limit); !errors.Is(err, domain.ErrInvalidFilter) {
			t.Errorf("ListFeaturedTitles(%d) error = %v, want %v", limit, err, domain.ErrInvalidFilter)
		}
	}
	if reader.calls != 0 {
		t.Fatalf("reader calls = %d, want zero for invalid limits", reader.calls)
	}
}

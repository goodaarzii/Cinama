package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/library/domain"
)

type CollectionRepository interface {
	List(context.Context, string, string, domain.Collection) ([]domain.SavedTitle, error)
	Add(context.Context, string, string, string, domain.Collection) (bool, error)
	Remove(context.Context, string, string, string, domain.Collection) error
}

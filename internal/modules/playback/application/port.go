package application

import (
	"context"

	"github.com/goodaarzii/Cinama/internal/modules/playback/domain"
)

type ProfileOwnership interface {
	CheckProfileOwnership(context.Context, string, string) error
}

type EntitlementChecker interface {
	Execute(context.Context, string) (bool, error)
}

type PlaybackRepository interface {
	Start(context.Context, string, string, domain.ContentType, string) (domain.Session, error)
	Stop(context.Context, string, string) error
}

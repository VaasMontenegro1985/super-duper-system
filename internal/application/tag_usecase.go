package application

import (
	"context"
	"strings"
	"time"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type TagUseCase struct {
	Repo TagRepo
}

func (uc TagUseCase) Create(ctx context.Context, systemID uuid.UUID, name string, description, color *string, isSystemDefined *bool) (domain.Tag, error) {
	if systemID == uuid.Nil || strings.TrimSpace(name) == "" {
		return domain.Tag{}, ErrBadRequest
	}
	sys := false
	if isSystemDefined != nil {
		sys = *isSystemDefined
	}
	t := domain.Tag{
		ID:              uuid.New(),
		SystemID:        systemID,
		Name:            strings.TrimSpace(name),
		Description:     description,
		Color:           color,
		IsSystemDefined: sys,
	}
	return uc.Repo.Create(ctx, t)
}

func (uc TagUseCase) Get(ctx context.Context, id uuid.UUID) (domain.Tag, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc TagUseCase) ListBySystem(ctx context.Context, systemID uuid.UUID, p Pagination) ([]domain.Tag, int, error) {
	return uc.Repo.ListBySystem(ctx, systemID, p)
}

func (uc TagUseCase) Update(ctx context.Context, id uuid.UUID, patch TagPatch) (domain.Tag, error) {
	return uc.Repo.Update(ctx, id, patch)
}

func (uc TagUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.Repo.Delete(ctx, id)
}

func (uc TagUseCase) AnalyticsBySystem(ctx context.Context, systemID uuid.UUID, from, to *time.Time, p Pagination) ([]domain.TagAnalyticsRow, int, error) {
	return uc.Repo.AnalyticsBySystem(ctx, systemID, from, to, p)
}



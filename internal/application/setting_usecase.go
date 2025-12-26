package application

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type SettingUseCase struct {
	Repo SettingRepo
}

func (uc SettingUseCase) Create(ctx context.Context, systemID uuid.UUID, scope, key string, value any, isSensitive *bool) (domain.Setting, error) {
	if systemID == uuid.Nil || strings.TrimSpace(scope) == "" || strings.TrimSpace(key) == "" {
		return domain.Setting{}, ErrBadRequest
	}
	sens := false
	if isSensitive != nil {
		sens = *isSensitive
	}
	s := domain.Setting{
		ID:          uuid.New(),
		SystemID:    systemID,
		Scope:       strings.TrimSpace(scope),
		Key:         strings.TrimSpace(key),
		Value:       value,
		IsSensitive: sens,
	}
	return uc.Repo.Create(ctx, s)
}

func (uc SettingUseCase) Get(ctx context.Context, id uuid.UUID) (domain.Setting, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc SettingUseCase) ListBySystem(ctx context.Context, systemID uuid.UUID, p Pagination) ([]domain.Setting, int, error) {
	return uc.Repo.ListBySystem(ctx, systemID, p)
}

func (uc SettingUseCase) Update(ctx context.Context, id uuid.UUID, value any, isSensitive *bool) (domain.Setting, error) {
	patch := SettingPatch{Value: value, IsSensitive: isSensitive}
	return uc.Repo.Update(ctx, id, patch)
}

func (uc SettingUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.Repo.Delete(ctx, id)
}



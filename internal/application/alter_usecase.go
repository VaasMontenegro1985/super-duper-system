package application

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type AlterUseCase struct {
	Repo AlterRepo
}

func (uc AlterUseCase) Create(ctx context.Context, systemID uuid.UUID, name string, isHost, isActive *bool, notes *string) (domain.Alter, error) {
	if systemID == uuid.Nil || strings.TrimSpace(name) == "" {
		return domain.Alter{}, ErrBadRequest
	}

	host := false
	if isHost != nil {
		host = *isHost
	}
	active := true
	if isActive != nil {
		active = *isActive
	}

	a := domain.Alter{
		ID:       uuid.New(),
		SystemID: systemID,
		Name:     strings.TrimSpace(name),
		IsHost:   host,
		IsActive: active,
		Notes:    notes,
	}
	return uc.Repo.Create(ctx, a)
}

func (uc AlterUseCase) Get(ctx context.Context, id uuid.UUID) (domain.Alter, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc AlterUseCase) ListBySystem(ctx context.Context, systemID uuid.UUID, p Pagination) ([]domain.Alter, int, error) {
	return uc.Repo.ListBySystem(ctx, systemID, p)
}

func (uc AlterUseCase) Update(ctx context.Context, id uuid.UUID, patch AlterPatch) (domain.Alter, error) {
	return uc.Repo.Update(ctx, id, patch)
}

func (uc AlterUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.Repo.Delete(ctx, id)
}



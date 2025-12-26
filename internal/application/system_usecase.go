package application

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type SystemUseCase struct {
	Repo SystemRepo
}

func (uc SystemUseCase) Create(ctx context.Context, userID uuid.UUID, displayName string, description, pronouns *string) (domain.System, error) {
	if userID == uuid.Nil || strings.TrimSpace(displayName) == "" {
		return domain.System{}, ErrBadRequest
	}
	s := domain.System{
		ID:          uuid.New(),
		UserID:      userID,
		DisplayName: strings.TrimSpace(displayName),
		Description: description,
		Pronouns:    pronouns,
	}
	return uc.Repo.Create(ctx, s)
}

func (uc SystemUseCase) Get(ctx context.Context, id uuid.UUID) (domain.System, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc SystemUseCase) List(ctx context.Context, p Pagination) ([]domain.System, int, error) {
	return uc.Repo.List(ctx, p)
}

func (uc SystemUseCase) Update(ctx context.Context, id uuid.UUID, patch SystemPatch) (domain.System, error) {
	return uc.Repo.Update(ctx, id, patch)
}

func (uc SystemUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.Repo.Delete(ctx, id)
}



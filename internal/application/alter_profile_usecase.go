package application

import (
	"context"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type AlterProfileUseCase struct {
	Repo AlterProfileRepo
}

func (uc AlterProfileUseCase) Get(ctx context.Context, alterID uuid.UUID) (domain.AlterProfile, error) {
	return uc.Repo.GetByAlterID(ctx, alterID)
}

func (uc AlterProfileUseCase) Upsert(ctx context.Context, alterID uuid.UUID, apparentAge *int, role, triggers *string, traits any, color *string) (domain.AlterProfile, error) {
	if alterID == uuid.Nil {
		return domain.AlterProfile{}, ErrBadRequest
	}
	p := domain.AlterProfile{
		AlterID:     alterID,
		ApparentAge: apparentAge,
		Role:        role,
		Triggers:    triggers,
		Traits:      traits,
		Color:       color,
	}
	return uc.Repo.Upsert(ctx, p)
}

func (uc AlterProfileUseCase) Delete(ctx context.Context, alterID uuid.UUID) error {
	return uc.Repo.Delete(ctx, alterID)
}



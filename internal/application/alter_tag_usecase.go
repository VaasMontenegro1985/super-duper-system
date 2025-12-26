package application

import (
	"context"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type AlterTagUseCase struct {
	Repo AlterTagRepo
}

func (uc AlterTagUseCase) Create(ctx context.Context, alterID, tagID uuid.UUID, note *string) (domain.AlterTag, error) {
	if alterID == uuid.Nil || tagID == uuid.Nil {
		return domain.AlterTag{}, ErrBadRequest
	}
	at := domain.AlterTag{
		AlterID: alterID,
		TagID:   tagID,
		Note:    note,
	}
	return uc.Repo.Create(ctx, at)
}

func (uc AlterTagUseCase) Get(ctx context.Context, alterID, tagID uuid.UUID) (domain.AlterTag, error) {
	return uc.Repo.Get(ctx, alterID, tagID)
}

func (uc AlterTagUseCase) ListByAlter(ctx context.Context, alterID uuid.UUID, p Pagination) ([]domain.AlterTag, int, error) {
	return uc.Repo.ListByAlter(ctx, alterID, p)
}

func (uc AlterTagUseCase) Delete(ctx context.Context, alterID, tagID uuid.UUID) error {
	return uc.Repo.Delete(ctx, alterID, tagID)
}



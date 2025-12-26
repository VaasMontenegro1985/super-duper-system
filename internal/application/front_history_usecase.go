package application

import (
	"context"
	"time"

	"github.com/google/uuid"
	"super-duper-system-try-2/internal/domain"
)

type FrontHistoryUseCase struct {
	Repo FrontHistoryRepo
}

func (uc FrontHistoryUseCase) Create(ctx context.Context, alterID uuid.UUID, enteredAt time.Time, exitedAt *time.Time, source, note *string) (domain.FrontHistory, error) {
	dur, err := ComputeDurationSeconds(enteredAt, exitedAt)
	if err != nil {
		return domain.FrontHistory{}, err
	}

	fh := domain.FrontHistory{
		ID:              uuid.New(),
		AlterID:         alterID,
		EnteredAt:       enteredAt,
		ExitedAt:        exitedAt,
		DurationSeconds: dur,
		Source:          source,
		Note:            note,
	}
	return uc.Repo.Create(ctx, fh)
}

func (uc FrontHistoryUseCase) Get(ctx context.Context, id uuid.UUID) (domain.FrontHistory, error) {
	return uc.Repo.GetByID(ctx, id)
}

func (uc FrontHistoryUseCase) ListByAlter(ctx context.Context, alterID uuid.UUID, p Pagination) ([]domain.FrontHistory, int, error) {
	return uc.Repo.ListByAlter(ctx, alterID, p)
}

func (uc FrontHistoryUseCase) Update(ctx context.Context, id uuid.UUID, patch UpdateFrontHistoryInput) (domain.FrontHistory, error) {
	cur, err := uc.Repo.GetByID(ctx, id)
	if err != nil {
		return domain.FrontHistory{}, err
	}

	entered := cur.EnteredAt
	if patch.EnteredAt != nil {
		entered = patch.EnteredAt.UTC()
	}
	var exited *time.Time
	if patch.ExitedAt != nil {
		t := patch.ExitedAt.UTC()
		exited = &t
	} else {
		exited = cur.ExitedAt
	}

	dur, err := ComputeDurationSeconds(entered, exited)
	if err != nil {
		return domain.FrontHistory{}, err
	}

	repoPatch := FrontHistoryPatch{
		EnteredAt:       patch.EnteredAt,
		ExitedAt:        patch.ExitedAt,
		DurationSeconds: dur,
		Source:          patch.Source,
		Note:            patch.Note,
	}
	return uc.Repo.Update(ctx, id, repoPatch)
}

func (uc FrontHistoryUseCase) Delete(ctx context.Context, id uuid.UUID) error {
	return uc.Repo.Delete(ctx, id)
}

func (uc FrontHistoryUseCase) BatchImport(ctx context.Context, items []domain.FrontHistory, continueOnError bool) (inserted int, failed int, errs []BatchItemError, err error) {
	return uc.Repo.BatchCreate(ctx, items, continueOnError)
}

type UpdateFrontHistoryInput struct {
	EnteredAt *time.Time
	ExitedAt  *time.Time
	Source    *string
	Note      *string
}

func ComputeDurationSeconds(enteredAt time.Time, exitedAt *time.Time) (int64, error) {
	if exitedAt == nil {
		return 0, nil
	}
	if exitedAt.Before(enteredAt) {
		return 0, ErrBadRequest
	}
	return int64(exitedAt.Sub(enteredAt).Seconds()), nil
}



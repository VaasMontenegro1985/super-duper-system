package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type FrontHistoryRepository struct {
	DB *sqlx.DB
}

type frontHistoryRow struct {
	ID              uuid.UUID  `db:"id"`
	AlterID         uuid.UUID  `db:"alter_id"`
	EnteredAt       time.Time  `db:"entered_at"`
	ExitedAt        *time.Time `db:"exited_at"`
	DurationSeconds int64      `db:"duration_seconds"`
	Source          *string    `db:"source"`
	Note            *string    `db:"note"`
	CreatedAt       time.Time  `db:"created_at"`
	UpdatedAt       time.Time  `db:"updated_at"`
}

func (r FrontHistoryRepository) Create(ctx context.Context, fh domain.FrontHistory) (domain.FrontHistory, error) {
	const q = `
INSERT INTO public.front_history (id, alter_id, entered_at, exited_at, duration_seconds, source, note)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING id, alter_id, entered_at, exited_at, duration_seconds, source, note, created_at, updated_at`
	var row frontHistoryRow
	if err := r.DB.GetContext(ctx, &row, q, fh.ID, fh.AlterID, fh.EnteredAt, fh.ExitedAt, fh.DurationSeconds, fh.Source, fh.Note); err != nil {
		return domain.FrontHistory{}, mapErr(err)
	}
	return mapFrontHistory(row), nil
}

func (r FrontHistoryRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.FrontHistory, error) {
	const q = `
SELECT id, alter_id, entered_at, exited_at, duration_seconds, source, note, created_at, updated_at
FROM public.front_history
WHERE id = $1`
	var row frontHistoryRow
	if err := r.DB.GetContext(ctx, &row, q, id); err != nil {
		return domain.FrontHistory{}, mapErr(err)
	}
	return mapFrontHistory(row), nil
}

func (r FrontHistoryRepository) ListByAlter(ctx context.Context, alterID uuid.UUID, p application.Pagination) ([]domain.FrontHistory, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.front_history WHERE alter_id = $1`, alterID); err != nil {
		return nil, 0, mapErr(err)
	}
	const q = `
SELECT id, alter_id, entered_at, exited_at, duration_seconds, source, note, created_at, updated_at
FROM public.front_history
WHERE alter_id = $1
ORDER BY entered_at DESC
LIMIT $2 OFFSET $3`
	rows := make([]frontHistoryRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, alterID, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.FrontHistory, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapFrontHistory(rr))
	}
	return out, total, nil
}

func (r FrontHistoryRepository) Update(ctx context.Context, id uuid.UUID, patch application.FrontHistoryPatch) (domain.FrontHistory, error) {
	const q = `
UPDATE public.front_history
SET
  entered_at = COALESCE($2, entered_at),
  exited_at = COALESCE($3, exited_at),
  duration_seconds = $4,
  source = COALESCE($5, source),
  note = COALESCE($6, note)
WHERE id = $1
RETURNING id, alter_id, entered_at, exited_at, duration_seconds, source, note, created_at, updated_at`
	var row frontHistoryRow
	if err := r.DB.GetContext(ctx, &row, q, id, patch.EnteredAt, patch.ExitedAt, patch.DurationSeconds, patch.Source, patch.Note); err != nil {
		return domain.FrontHistory{}, mapErr(err)
	}
	return mapFrontHistory(row), nil
}

func (r FrontHistoryRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.front_history WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func (r FrontHistoryRepository) BatchCreate(ctx context.Context, items []domain.FrontHistory, continueOnError bool) (inserted int, failed int, errs []application.BatchItemError, err error) {
	tx, err := r.DB.BeginTxx(ctx, nil)
	if err != nil {
		return 0, 0, nil, err
	}
	defer func() {
		if err != nil {
			_ = tx.Rollback()
		}
	}()

	const q = `
INSERT INTO public.front_history (id, alter_id, entered_at, exited_at, duration_seconds, source, note)
VALUES ($1, $2, $3, $4, $5, $6, $7)`

	for idx, it := range items {
		if _, e := tx.ExecContext(ctx, q, it.ID, it.AlterID, it.EnteredAt, it.ExitedAt, it.DurationSeconds, it.Source, it.Note); e != nil {
			mapped := mapErr(e)
			if !continueOnError {
				err = mapped
				return 0, 0, nil, err
			}
			failed++
			errs = append(errs, application.BatchItemError{Index: idx, Err: mapped})
			continue
		}
		inserted++
	}

	if err = tx.Commit(); err != nil {
		return 0, 0, nil, err
	}
	return inserted, failed, errs, nil
}

func mapFrontHistory(rw frontHistoryRow) domain.FrontHistory {
	return domain.FrontHistory{
		ID:              rw.ID,
		AlterID:         rw.AlterID,
		EnteredAt:       rw.EnteredAt,
		ExitedAt:        rw.ExitedAt,
		DurationSeconds: rw.DurationSeconds,
		Source:          rw.Source,
		Note:            rw.Note,
		CreatedAt:       rw.CreatedAt,
		UpdatedAt:       rw.UpdatedAt,
	}
}



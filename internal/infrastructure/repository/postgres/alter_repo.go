package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type AlterRepository struct {
	DB *sqlx.DB
}

type alterRow struct {
	ID               uuid.UUID `db:"id"`
	SystemID         uuid.UUID `db:"system_id"`
	Name             string    `db:"name"`
	IsHost           bool      `db:"is_host"`
	IsActive         bool      `db:"is_active"`
	TotalSessions    int       `db:"total_sessions"`
	FrontTimeSeconds int64     `db:"front_time_seconds"`
	Notes            *string   `db:"notes"`
	CreatedAt        time.Time `db:"created_at"`
	UpdatedAt        time.Time `db:"updated_at"`
}

func (r AlterRepository) Create(ctx context.Context, a domain.Alter) (domain.Alter, error) {
	const q = `
INSERT INTO public.alters (id, system_id, name, is_host, is_active, notes)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, system_id, name, is_host, is_active, total_sessions, front_time_seconds, notes, created_at, updated_at`
	var row alterRow
	if err := r.DB.GetContext(ctx, &row, q, a.ID, a.SystemID, a.Name, a.IsHost, a.IsActive, a.Notes); err != nil {
		return domain.Alter{}, mapErr(err)
	}
	return mapAlter(row), nil
}

func (r AlterRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Alter, error) {
	const q = `
SELECT id, system_id, name, is_host, is_active, total_sessions, front_time_seconds, notes, created_at, updated_at
FROM public.alters
WHERE id = $1`
	var row alterRow
	if err := r.DB.GetContext(ctx, &row, q, id); err != nil {
		return domain.Alter{}, mapErr(err)
	}
	return mapAlter(row), nil
}

func (r AlterRepository) ListBySystem(ctx context.Context, systemID uuid.UUID, p application.Pagination) ([]domain.Alter, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.alters WHERE system_id = $1`, systemID); err != nil {
		return nil, 0, mapErr(err)
	}
	const q = `
SELECT id, system_id, name, is_host, is_active, total_sessions, front_time_seconds, notes, created_at, updated_at
FROM public.alters
WHERE system_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3`
	rows := make([]alterRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, systemID, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Alter, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapAlter(rr))
	}
	return out, total, nil
}

func (r AlterRepository) Update(ctx context.Context, id uuid.UUID, patch application.AlterPatch) (domain.Alter, error) {
	const q = `
UPDATE public.alters
SET
  name = COALESCE($2, name),
  is_host = COALESCE($3, is_host),
  is_active = COALESCE($4, is_active),
  notes = COALESCE($5, notes)
WHERE id = $1
RETURNING id, system_id, name, is_host, is_active, total_sessions, front_time_seconds, notes, created_at, updated_at`
	var row alterRow
	if err := r.DB.GetContext(ctx, &row, q, id, patch.Name, patch.IsHost, patch.IsActive, patch.Notes); err != nil {
		return domain.Alter{}, mapErr(err)
	}
	return mapAlter(row), nil
}

func (r AlterRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.alters WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func mapAlter(rw alterRow) domain.Alter {
	return domain.Alter{
		ID:               rw.ID,
		SystemID:         rw.SystemID,
		Name:             rw.Name,
		IsHost:           rw.IsHost,
		IsActive:         rw.IsActive,
		TotalSessions:    rw.TotalSessions,
		FrontTimeSeconds: rw.FrontTimeSeconds,
		Notes:            rw.Notes,
		CreatedAt:        rw.CreatedAt,
		UpdatedAt:        rw.UpdatedAt,
	}
}



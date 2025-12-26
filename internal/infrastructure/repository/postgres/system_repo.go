package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type SystemRepository struct {
	DB *sqlx.DB
}

type systemRow struct {
	ID          uuid.UUID `db:"id"`
	UserID      uuid.UUID `db:"user_id"`
	DisplayName string    `db:"display_name"`
	Description *string   `db:"description"`
	Pronouns    *string   `db:"pronouns"`
	TotalAlters int       `db:"total_alters"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (r SystemRepository) Create(ctx context.Context, s domain.System) (domain.System, error) {
	const q = `
INSERT INTO public.systems (id, user_id, display_name, description, pronouns)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, user_id, display_name, description, pronouns, total_alters, created_at, updated_at`
	var row systemRow
	if err := r.DB.GetContext(ctx, &row, q, s.ID, s.UserID, s.DisplayName, s.Description, s.Pronouns); err != nil {
		return domain.System{}, mapErr(err)
	}
	return mapSystem(row), nil
}

func (r SystemRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.System, error) {
	const q = `
SELECT id, user_id, display_name, description, pronouns, total_alters, created_at, updated_at
FROM public.systems
WHERE id = $1`
	var row systemRow
	if err := r.DB.GetContext(ctx, &row, q, id); err != nil {
		return domain.System{}, mapErr(err)
	}
	return mapSystem(row), nil
}

func (r SystemRepository) List(ctx context.Context, p application.Pagination) ([]domain.System, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.systems`); err != nil {
		return nil, 0, mapErr(err)
	}

	const q = `
SELECT id, user_id, display_name, description, pronouns, total_alters, created_at, updated_at
FROM public.systems
ORDER BY created_at DESC
LIMIT $1 OFFSET $2`
	rows := make([]systemRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.System, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapSystem(rr))
	}
	return out, total, nil
}

func (r SystemRepository) Update(ctx context.Context, id uuid.UUID, patch application.SystemPatch) (domain.System, error) {
	const q = `
UPDATE public.systems
SET
  display_name = COALESCE($2, display_name),
  description = COALESCE($3, description),
  pronouns = COALESCE($4, pronouns)
WHERE id = $1
RETURNING id, user_id, display_name, description, pronouns, total_alters, created_at, updated_at`
	var row systemRow
	if err := r.DB.GetContext(ctx, &row, q, id, patch.DisplayName, patch.Description, patch.Pronouns); err != nil {
		return domain.System{}, mapErr(err)
	}
	return mapSystem(row), nil
}

func (r SystemRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.systems WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func mapSystem(rw systemRow) domain.System {
	return domain.System{
		ID:          rw.ID,
		UserID:      rw.UserID,
		DisplayName: rw.DisplayName,
		Description: rw.Description,
		Pronouns:    rw.Pronouns,
		TotalAlters: rw.TotalAlters,
		CreatedAt:   rw.CreatedAt,
		UpdatedAt:   rw.UpdatedAt,
	}
}



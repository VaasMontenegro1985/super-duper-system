package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type TagRepository struct {
	DB *sqlx.DB
}

type tagRow struct {
	ID              uuid.UUID `db:"id"`
	SystemID        uuid.UUID `db:"system_id"`
	Name            string    `db:"name"`
	Description     *string   `db:"description"`
	Color           *string   `db:"color"`
	IsSystemDefined bool      `db:"is_system_defined"`
	CreatedAt       time.Time `db:"created_at"`
	UpdatedAt       time.Time `db:"updated_at"`
}

func (r TagRepository) Create(ctx context.Context, t domain.Tag) (domain.Tag, error) {
	const q = `
INSERT INTO public.tags (id, system_id, name, description, color, is_system_defined)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING id, system_id, name, description, color, is_system_defined, created_at, updated_at`
	var row tagRow
	if err := r.DB.GetContext(ctx, &row, q, t.ID, t.SystemID, t.Name, t.Description, t.Color, t.IsSystemDefined); err != nil {
		return domain.Tag{}, mapErr(err)
	}
	return mapTag(row), nil
}

func (r TagRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Tag, error) {
	const q = `
SELECT id, system_id, name, description, color, is_system_defined, created_at, updated_at
FROM public.tags
WHERE id = $1`
	var row tagRow
	if err := r.DB.GetContext(ctx, &row, q, id); err != nil {
		return domain.Tag{}, mapErr(err)
	}
	return mapTag(row), nil
}

func (r TagRepository) ListBySystem(ctx context.Context, systemID uuid.UUID, p application.Pagination) ([]domain.Tag, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.tags WHERE system_id = $1`, systemID); err != nil {
		return nil, 0, mapErr(err)
	}
	const q = `
SELECT id, system_id, name, description, color, is_system_defined, created_at, updated_at
FROM public.tags
WHERE system_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3`
	rows := make([]tagRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, systemID, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Tag, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapTag(rr))
	}
	return out, total, nil
}

func (r TagRepository) Update(ctx context.Context, id uuid.UUID, patch application.TagPatch) (domain.Tag, error) {
	const q = `
UPDATE public.tags
SET
  name = COALESCE($2, name),
  description = COALESCE($3, description),
  color = COALESCE($4, color),
  is_system_defined = COALESCE($5, is_system_defined)
WHERE id = $1
RETURNING id, system_id, name, description, color, is_system_defined, created_at, updated_at`
	var row tagRow
	if err := r.DB.GetContext(ctx, &row, q, id, patch.Name, patch.Description, patch.Color, patch.IsSystemDefined); err != nil {
		return domain.Tag{}, mapErr(err)
	}
	return mapTag(row), nil
}

func (r TagRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.tags WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

type tagAnalyticsRow struct {
	TagID               uuid.UUID `db:"tag_id"`
	TagName             string    `db:"tag_name"`
	AltersCount          int       `db:"alters_count"`
	SessionsCount        int       `db:"sessions_count"`
	TotalFrontTimeSeconds int64    `db:"total_front_time_seconds"`
}

func (r TagRepository) AnalyticsBySystem(ctx context.Context, systemID uuid.UUID, from, to *time.Time, p application.Pagination) ([]domain.TagAnalyticsRow, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.tags WHERE system_id = $1`, systemID); err != nil {
		return nil, 0, mapErr(err)
	}

	const q = `
SELECT
  t.id AS tag_id,
  t.name AS tag_name,
  COUNT(DISTINCT at.alter_id)::int AS alters_count,
  COUNT(fh.id)::int AS sessions_count,
  COALESCE(SUM(fh.duration_seconds), 0)::bigint AS total_front_time_seconds
FROM public.tags t
LEFT JOIN public.alter_tags at ON at.tag_id = t.id
LEFT JOIN public.front_history fh ON fh.alter_id = at.alter_id
  AND ($2::timestamptz IS NULL OR fh.entered_at >= $2::timestamptz)
  AND ($3::timestamptz IS NULL OR fh.entered_at < $3::timestamptz)
WHERE t.system_id = $1
GROUP BY t.id, t.name
ORDER BY total_front_time_seconds DESC, t.name ASC
LIMIT $4 OFFSET $5`

	rows := make([]tagAnalyticsRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, systemID, from, to, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.TagAnalyticsRow, 0, len(rows))
	for _, rr := range rows {
		out = append(out, domain.TagAnalyticsRow{
			TagID:               rr.TagID,
			TagName:             rr.TagName,
			AltersCount:          rr.AltersCount,
			SessionsCount:        rr.SessionsCount,
			TotalFrontTimeSeconds: rr.TotalFrontTimeSeconds,
		})
	}
	return out, total, nil
}

func mapTag(rw tagRow) domain.Tag {
	return domain.Tag{
		ID:              rw.ID,
		SystemID:        rw.SystemID,
		Name:            rw.Name,
		Description:     rw.Description,
		Color:           rw.Color,
		IsSystemDefined: rw.IsSystemDefined,
		CreatedAt:       rw.CreatedAt,
		UpdatedAt:       rw.UpdatedAt,
	}
}



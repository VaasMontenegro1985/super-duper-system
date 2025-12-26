package postgres

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type AlterTagRepository struct {
	DB *sqlx.DB
}

type alterTagRow struct {
	AlterID   uuid.UUID `db:"alter_id"`
	TagID     uuid.UUID `db:"tag_id"`
	Note      *string   `db:"note"`
	AddedAt   time.Time `db:"added_at"`
	CreatedAt time.Time `db:"created_at"`
	UpdatedAt time.Time `db:"updated_at"`
}

func (r AlterTagRepository) Create(ctx context.Context, at domain.AlterTag) (domain.AlterTag, error) {
	const q = `
INSERT INTO public.alter_tags (alter_id, tag_id, note)
VALUES ($1, $2, $3)
RETURNING alter_id, tag_id, note, added_at, created_at, updated_at`
	var row alterTagRow
	if err := r.DB.GetContext(ctx, &row, q, at.AlterID, at.TagID, at.Note); err != nil {
		return domain.AlterTag{}, mapErr(err)
	}
	return mapAlterTag(row), nil
}

func (r AlterTagRepository) Get(ctx context.Context, alterID, tagID uuid.UUID) (domain.AlterTag, error) {
	const q = `
SELECT alter_id, tag_id, note, added_at, created_at, updated_at
FROM public.alter_tags
WHERE alter_id = $1 AND tag_id = $2`
	var row alterTagRow
	if err := r.DB.GetContext(ctx, &row, q, alterID, tagID); err != nil {
		return domain.AlterTag{}, mapErr(err)
	}
	return mapAlterTag(row), nil
}

func (r AlterTagRepository) ListByAlter(ctx context.Context, alterID uuid.UUID, p application.Pagination) ([]domain.AlterTag, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.alter_tags WHERE alter_id = $1`, alterID); err != nil {
		return nil, 0, mapErr(err)
	}
	const q = `
SELECT alter_id, tag_id, note, added_at, created_at, updated_at
FROM public.alter_tags
WHERE alter_id = $1
ORDER BY added_at DESC
LIMIT $2 OFFSET $3`
	rows := make([]alterTagRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, alterID, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.AlterTag, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapAlterTag(rr))
	}
	return out, total, nil
}

func (r AlterTagRepository) Delete(ctx context.Context, alterID, tagID uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.alter_tags WHERE alter_id = $1 AND tag_id = $2`, alterID, tagID)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func mapAlterTag(rw alterTagRow) domain.AlterTag {
	return domain.AlterTag{
		AlterID:   rw.AlterID,
		TagID:     rw.TagID,
		Note:      rw.Note,
		AddedAt:   rw.AddedAt,
		CreatedAt: rw.CreatedAt,
		UpdatedAt: rw.UpdatedAt,
	}
}



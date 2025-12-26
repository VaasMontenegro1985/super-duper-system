package postgres

import (
	"context"
	"encoding/json"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type SettingRepository struct {
	DB *sqlx.DB
}

type settingRow struct {
	ID          uuid.UUID `db:"id"`
	SystemID    uuid.UUID `db:"system_id"`
	Scope       string    `db:"scope"`
	Key         string    `db:"key"`
	Value       []byte    `db:"value"`
	IsSensitive bool      `db:"is_sensitive"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (r SettingRepository) Create(ctx context.Context, s domain.Setting) (domain.Setting, error) {
	valJSON, err := json.Marshal(s.Value)
	if err != nil {
		return domain.Setting{}, application.ErrBadRequest
	}
	const q = `
INSERT INTO public.settings (id, system_id, scope, key, value, is_sensitive)
VALUES ($1, $2, $3, $4, $5::jsonb, $6)
RETURNING id, system_id, scope, key, value::jsonb, is_sensitive, created_at, updated_at`
	var row settingRow
	if err := r.DB.GetContext(ctx, &row, q, s.ID, s.SystemID, s.Scope, s.Key, valJSON, s.IsSensitive); err != nil {
		return domain.Setting{}, mapErr(err)
	}
	return mapSetting(row), nil
}

func (r SettingRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.Setting, error) {
	const q = `
SELECT id, system_id, scope, key, value::jsonb, is_sensitive, created_at, updated_at
FROM public.settings
WHERE id = $1`
	var row settingRow
	if err := r.DB.GetContext(ctx, &row, q, id); err != nil {
		return domain.Setting{}, mapErr(err)
	}
	return mapSetting(row), nil
}

func (r SettingRepository) ListBySystem(ctx context.Context, systemID uuid.UUID, p application.Pagination) ([]domain.Setting, int, error) {
	var total int
	if err := r.DB.GetContext(ctx, &total, `SELECT COUNT(*) FROM public.settings WHERE system_id = $1`, systemID); err != nil {
		return nil, 0, mapErr(err)
	}
	const q = `
SELECT id, system_id, scope, key, value::jsonb, is_sensitive, created_at, updated_at
FROM public.settings
WHERE system_id = $1
ORDER BY created_at DESC
LIMIT $2 OFFSET $3`
	rows := make([]settingRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, systemID, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}
	out := make([]domain.Setting, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapSetting(rr))
	}
	return out, total, nil
}

func (r SettingRepository) Update(ctx context.Context, id uuid.UUID, patch application.SettingPatch) (domain.Setting, error) {
	valJSON, err := json.Marshal(patch.Value)
	if err != nil {
		return domain.Setting{}, application.ErrBadRequest
	}
	const q = `
UPDATE public.settings
SET
  value = $2::jsonb,
  is_sensitive = COALESCE($3, is_sensitive)
WHERE id = $1
RETURNING id, system_id, scope, key, value::jsonb, is_sensitive, created_at, updated_at`
	var row settingRow
	if err := r.DB.GetContext(ctx, &row, q, id, valJSON, patch.IsSensitive); err != nil {
		return domain.Setting{}, mapErr(err)
	}
	return mapSetting(row), nil
}

func (r SettingRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.settings WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func mapSetting(rw settingRow) domain.Setting {
	var val any
	if len(rw.Value) > 0 {
		_ = json.Unmarshal(rw.Value, &val)
	}
	return domain.Setting{
		ID:          rw.ID,
		SystemID:    rw.SystemID,
		Scope:       rw.Scope,
		Key:         rw.Key,
		Value:       val,
		IsSensitive: rw.IsSensitive,
		CreatedAt:   rw.CreatedAt,
		UpdatedAt:   rw.UpdatedAt,
	}
}



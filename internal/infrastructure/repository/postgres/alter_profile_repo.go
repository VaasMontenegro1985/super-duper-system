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

type AlterProfileRepository struct {
	DB *sqlx.DB
}

type alterProfileRow struct {
	AlterID     uuid.UUID `db:"alter_id"`
	ApparentAge *int      `db:"apparent_age"`
	Role        *string   `db:"role"`
	Triggers    *string   `db:"triggers"`
	Traits      []byte    `db:"traits"`
	Color       *string   `db:"color"`
	CreatedAt   time.Time `db:"created_at"`
	UpdatedAt   time.Time `db:"updated_at"`
}

func (r AlterProfileRepository) GetByAlterID(ctx context.Context, alterID uuid.UUID) (domain.AlterProfile, error) {
	const q = `
SELECT alter_id, apparent_age, role, triggers, COALESCE(traits, '{}'::jsonb)::jsonb AS traits, color, created_at, updated_at
FROM public.alter_profiles
WHERE alter_id = $1`
	var row alterProfileRow
	if err := r.DB.GetContext(ctx, &row, q, alterID); err != nil {
		return domain.AlterProfile{}, mapErr(err)
	}
	return mapAlterProfile(row), nil
}

func (r AlterProfileRepository) Upsert(ctx context.Context, profile domain.AlterProfile) (domain.AlterProfile, error) {
	traitsJSON, err := json.Marshal(profile.Traits)
	if err != nil {
		return domain.AlterProfile{}, application.ErrBadRequest
	}
	const q = `
INSERT INTO public.alter_profiles (alter_id, apparent_age, role, triggers, traits, color)
VALUES ($1, $2, $3, $4, $5::jsonb, $6)
ON CONFLICT (alter_id) DO UPDATE SET
  apparent_age = EXCLUDED.apparent_age,
  role = EXCLUDED.role,
  triggers = EXCLUDED.triggers,
  traits = EXCLUDED.traits,
  color = EXCLUDED.color
RETURNING alter_id, apparent_age, role, triggers, COALESCE(traits, '{}'::jsonb)::jsonb AS traits, color, created_at, updated_at`
	var row alterProfileRow
	if err := r.DB.GetContext(ctx, &row, q, profile.AlterID, profile.ApparentAge, profile.Role, profile.Triggers, traitsJSON, profile.Color); err != nil {
		return domain.AlterProfile{}, mapErr(err)
	}
	return mapAlterProfile(row), nil
}

func (r AlterProfileRepository) Delete(ctx context.Context, alterID uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.alter_profiles WHERE alter_id = $1`, alterID)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func mapAlterProfile(rw alterProfileRow) domain.AlterProfile {
	var traits any
	if len(rw.Traits) > 0 {
		_ = json.Unmarshal(rw.Traits, &traits)
	}
	return domain.AlterProfile{
		AlterID:     rw.AlterID,
		ApparentAge: rw.ApparentAge,
		Role:        rw.Role,
		Triggers:    rw.Triggers,
		Traits:      traits,
		Color:       rw.Color,
		CreatedAt:   rw.CreatedAt,
		UpdatedAt:   rw.UpdatedAt,
	}
}



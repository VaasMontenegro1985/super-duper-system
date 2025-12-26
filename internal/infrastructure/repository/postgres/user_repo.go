package postgres

import (
	"context"
	"database/sql"
	"time"

	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"super-duper-system-try-2/internal/application"
	"super-duper-system-try-2/internal/domain"
)

type UserRepository struct {
	DB *sqlx.DB
}

type userRow struct {
	ID           uuid.UUID      `db:"id"`
	Username     string         `db:"username"`
	Email        string         `db:"email"`
	PasswordHash string         `db:"password_hash"`
	IsActive     bool           `db:"is_active"`
	LastLogin    sql.NullTime   `db:"last_login"`
	CreatedAt    time.Time      `db:"created_at"`
	UpdatedAt    time.Time      `db:"updated_at"`
}

func (r UserRepository) Create(ctx context.Context, u domain.User) (domain.User, error) {
	const q = `
INSERT INTO public.users (id, username, email, password_hash, is_active)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, username, email, password_hash, is_active, last_login, created_at, updated_at`
	var row userRow
	if err := r.DB.GetContext(ctx, &row, q, u.ID, u.Username, u.Email, u.PasswordHash, u.IsActive); err != nil {
		return domain.User{}, mapErr(err)
	}
	return mapUser(row), nil
}

func (r UserRepository) GetByID(ctx context.Context, id uuid.UUID) (domain.User, error) {
	const q = `
SELECT id, username, email, ''::text AS password_hash, is_active, last_login, created_at, updated_at
FROM public.users
WHERE id = $1`
	var row userRow
	if err := r.DB.GetContext(ctx, &row, q, id); err != nil {
		return domain.User{}, mapErr(err)
	}
	return mapUser(row), nil
}

func (r UserRepository) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	const q = `
SELECT id, username, email, password_hash, is_active, last_login, created_at, updated_at
FROM public.users
WHERE username = $1`
	var row userRow
	if err := r.DB.GetContext(ctx, &row, q, username); err != nil {
		return domain.User{}, mapErr(err)
	}
	return mapUser(row), nil
}

func (r UserRepository) List(ctx context.Context, p application.Pagination) ([]domain.User, int, error) {
	const qc = `SELECT COUNT(*) FROM public.users`
	var total int
	if err := r.DB.GetContext(ctx, &total, qc); err != nil {
		return nil, 0, mapErr(err)
	}

	const q = `
SELECT id, username, email, ''::text AS password_hash, is_active, last_login, created_at, updated_at
FROM public.users
ORDER BY created_at DESC
LIMIT $1 OFFSET $2`
	rows := make([]userRow, 0)
	if err := r.DB.SelectContext(ctx, &rows, q, p.Limit, p.Offset); err != nil {
		return nil, 0, mapErr(err)
	}

	out := make([]domain.User, 0, len(rows))
	for _, rr := range rows {
		out = append(out, mapUser(rr))
	}
	return out, total, nil
}

func (r UserRepository) Update(ctx context.Context, id uuid.UUID, patch application.UserPatch) (domain.User, error) {
	const q = `
UPDATE public.users
SET
  email = COALESCE($2, email),
  is_active = COALESCE($3, is_active)
WHERE id = $1
RETURNING id, username, email, ''::text AS password_hash, is_active, last_login, created_at, updated_at`

	var row userRow
	if err := r.DB.GetContext(ctx, &row, q, id, patch.Email, patch.IsActive); err != nil {
		return domain.User{}, mapErr(err)
	}
	return mapUser(row), nil
}

func (r UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res, err := r.DB.ExecContext(ctx, `DELETE FROM public.users WHERE id = $1`, id)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func (r UserRepository) UpdateLastLogin(ctx context.Context, id uuid.UUID, t time.Time) error {
	res, err := r.DB.ExecContext(ctx, `UPDATE public.users SET last_login = $2 WHERE id = $1`, id, t)
	if err != nil {
		return mapErr(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return application.ErrNotFound
	}
	return nil
}

func mapUser(rw userRow) domain.User {
	var last *time.Time
	if rw.LastLogin.Valid {
		t := rw.LastLogin.Time
		last = &t
	}
	return domain.User{
		ID:           rw.ID,
		Username:     rw.Username,
		Email:        rw.Email,
		PasswordHash: rw.PasswordHash,
		IsActive:     rw.IsActive,
		LastLogin:    last,
		CreatedAt:    rw.CreatedAt,
		UpdatedAt:    rw.UpdatedAt,
	}
}



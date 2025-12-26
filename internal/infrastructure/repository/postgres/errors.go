package postgres

import (
	"database/sql"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"super-duper-system-try-2/internal/application"
)

func mapErr(err error) error {
	if err == nil {
		return nil
	}
	if err == sql.ErrNoRows {
		return application.ErrNotFound
	}
	var pgErr *pgconn.PgError
	if ok := errors.As(err, &pgErr); ok {
		switch pgErr.Code {
		case "23503", "23505":
			return application.ErrConflict
		}
	}
	return err
}



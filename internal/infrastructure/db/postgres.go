package db

import (
	"context"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/rs/zerolog"
	_ "github.com/jackc/pgx/v5/stdlib"
)

func MustConnect(dsn string, log zerolog.Logger) *sqlx.DB {
	db, err := sqlx.Open("pgx", dsn)
	if err != nil {
		log.Fatal().Err(err).Msg("db open failed")
	}

	db.SetMaxOpenConns(20)
	db.SetMaxIdleConns(10)
	db.SetConnMaxLifetime(30 * time.Minute)

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := db.PingContext(ctx); err != nil {
		log.Fatal().Err(err).Msg("db ping failed")
	}
	return db
}



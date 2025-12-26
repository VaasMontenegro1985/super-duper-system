package logger

import (
	"os"
	"strings"

	"github.com/rs/zerolog"
)

func New(level string, env string) zerolog.Logger {
	lvl, err := zerolog.ParseLevel(strings.ToLower(level))
	if err != nil {
		lvl = zerolog.InfoLevel
	}

	zerolog.TimeFieldFormat = zerolog.TimeFormatUnixMs
	if strings.ToLower(env) == "local" {
		zerolog.TimeFieldFormat = "2006-01-02T15:04:05.000Z07:00"
	}

	l := zerolog.New(os.Stdout).Level(lvl).With().Timestamp().Logger()
	return l
}



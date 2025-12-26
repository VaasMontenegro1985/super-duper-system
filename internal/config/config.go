package config

import (
	"fmt"
	"os"

	"github.com/joho/godotenv"
)

type DBConfig struct {
	Host    string
	Port    string
	User    string
	Pass    string
	Name    string
	SSLMode string
}

func (c DBConfig) DSN() string {
	return fmt.Sprintf(
		"host=%s port=%s user=%s password=%s dbname=%s sslmode=%s",
		c.Host, c.Port, c.User, c.Pass, c.Name, c.SSLMode,
	)
}

type Config struct {
	AppEnv   string
	AppPort  string
	LogLevel string
	DB       DBConfig
}

func MustLoad() Config {
	_ = loadEnvFiles()

	cfg := Config{
		AppEnv:   getEnv("APP_ENV", "local"),
		AppPort: getEnv("APP_PORT", "8080"),
		LogLevel: getEnv("LOG_LEVEL", "info"),
		DB: DBConfig{
			Host:    getEnv("DB_HOST", "localhost"),
			Port:    getEnv("DB_PORT", "5432"),
			User:    getEnv("DB_USER", "Admin"),
			Pass:    getEnv("DB_PASSWORD", "Admin"),
			Name:    getEnv("DB_NAME", "database"),
			SSLMode: getEnv("DB_SSLMODE", "disable"),
		},
	}

	if cfg.DB.Host == "" || cfg.DB.User == "" || cfg.DB.Name == "" {
		panic("invalid DB config")
	}
	return cfg
}

func loadEnvFiles() error {
	if path := os.Getenv("CONFIG_FILE"); path != "" {
		return godotenv.Overload(path)
	}
	_ = godotenv.Overload(".env")
	_ = godotenv.Overload("config.env")
	return nil
}

func getEnv(key, def string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return def
}



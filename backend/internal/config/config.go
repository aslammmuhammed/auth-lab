package config

import (
	"os"

	"github.com/joho/godotenv"
)

// Config holds everything the app needs from the environment. In later phases
// we'll add JWTSecret and TokenTTL here.
type Config struct {
	Port  string
	DBDSN string
}

// Load reads a .env file if present (ignored in production where real env vars
// are set), then falls back to sensible local defaults.
func Load() *Config {
	_ = godotenv.Load() // fine if the file doesn't exist

	return &Config{
		Port:  getEnv("PORT", "8080"),
		DBDSN: getEnv("DB_DSN", "host=localhost user=postgres password=postgres dbname=authlab port=5432 sslmode=disable"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

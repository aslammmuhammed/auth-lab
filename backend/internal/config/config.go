package config

import (
	"os"
	"strconv"
	"time"

	"github.com/joho/godotenv"
)

// Config holds everything the app needs from the environment.
type Config struct {
	Port      string
	DBDSN     string
	JWTSecret string        // signs/verifies JWTs (Phase 1)
	JWTTTL    time.Duration // how long a token stays valid

	// Bootstrap admin, seeded on startup (Phase 2).
	AdminEmail    string
	AdminPassword string
}

func Load() *Config {
	_ = godotenv.Load() // fine if the file doesn't exist

	return &Config{
		Port:          getEnv("PORT", "8080"),
		DBDSN:         getEnv("DB_DSN", "host=localhost user=postgres password=postgres dbname=authlab port=5432 sslmode=disable"),
		JWTSecret:     getEnv("JWT_SECRET", "dev-only-secret-change-me"),
		JWTTTL:        time.Duration(getEnvInt("JWT_TTL_MINUTES", 60)) * time.Minute,
		AdminEmail:    getEnv("ADMIN_EMAIL", "admin@authlab.local"),
		AdminPassword: getEnv("ADMIN_PASSWORD", "admin1234"),
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

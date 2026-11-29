package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

// Database contains PostgreSQL connection and pool settings.
type Database struct {
	Host     string
	Port     uint16
	Username string
	Name     string
	Password string
	SSLMode  string
	Pool     DatabasePool
}

// DatabasePool controls the limits applied to the database/sql pool.
type DatabasePool struct {
	MaxOpen     int
	MaxIdle     int
	MaxLifetime time.Duration
	MaxIdleTime time.Duration
}

// LoadMigrationDatabase loads the target database with the shared application credentials.
func LoadMigrationDatabase() (Database, error) {
	return loadDatabase("DB_USERNAME", "DB_PASSWORD")
}

func loadDatabase(usernameKey, passwordKey string) (Database, error) {
	database := Database{
		Host:     strings.TrimSpace(os.Getenv("DB_HOST")),
		Username: strings.TrimSpace(os.Getenv(usernameKey)),
		Name:     strings.TrimSpace(os.Getenv("DB_NAME")),
		Password: os.Getenv(passwordKey),
		SSLMode:  strings.TrimSpace(os.Getenv("DB_SSL_MODE")),
	}
	for _, field := range []struct{ key, value string }{
		{"DB_HOST", database.Host}, {"DB_NAME", database.Name},
		{usernameKey, database.Username}, {passwordKey, database.Password},
	} {
		if field.value == "" {
			return Database{}, fmt.Errorf("%s is required", field.key)
		}
	}

	if database.SSLMode == "" {
		database.SSLMode = "verify-full"
	}
	switch database.SSLMode {
	case "disable", "allow", "prefer", "require", "verify-ca", "verify-full":
	default:
		return Database{}, fmt.Errorf("DB_SSL_MODE is invalid")
	}

	port, err := intSetting("DB_PORT", 5432, 1)
	if err != nil {
		return Database{}, err
	}
	if port > 65535 {
		return Database{}, fmt.Errorf("DB_PORT must be at most 65535")
	}
	database.Port = uint16(port)

	pool, err := loadDatabasePool()
	if err != nil {
		return Database{}, err
	}
	database.Pool = pool
	return database, nil
}

func loadDatabasePool() (DatabasePool, error) {
	maxOpen, err := intSetting("DB_MAX_OPEN_CONNS", 10, 1)
	if err != nil {
		return DatabasePool{}, err
	}
	maxIdle, err := intSetting("DB_MAX_IDLE_CONNS", min(5, maxOpen), 0)
	if err != nil {
		return DatabasePool{}, err
	}
	if maxIdle > maxOpen {
		return DatabasePool{}, fmt.Errorf("DB_MAX_IDLE_CONNS cannot exceed DB_MAX_OPEN_CONNS")
	}

	maxLifetime, err := durationSetting("DB_CONN_MAX_LIFETIME", 30*time.Minute)
	if err != nil {
		return DatabasePool{}, err
	}
	maxIdleTime, err := durationSetting("DB_CONN_MAX_IDLE_TIME", 5*time.Minute)
	if err != nil {
		return DatabasePool{}, err
	}

	return DatabasePool{
		MaxOpen: maxOpen, MaxIdle: maxIdle,
		MaxLifetime: maxLifetime, MaxIdleTime: maxIdleTime,
	}, nil
}

func intSetting(key string, fallback, minimum int) (int, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := strconv.Atoi(raw)
	if err != nil || value < minimum {
		return 0, fmt.Errorf("%s must be an integer of at least %d", key, minimum)
	}
	return value, nil
}

func durationSetting(key string, fallback time.Duration) (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(key))
	if raw == "" {
		return fallback, nil
	}
	value, err := time.ParseDuration(raw)
	if err != nil || value < 0 {
		return 0, fmt.Errorf("%s must be a non-negative duration", key)
	}
	return value, nil
}

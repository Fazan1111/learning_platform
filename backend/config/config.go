package config

import (
	"errors"
	"os"
	"strings"
)

// App contains runtime configuration loaded at startup.
type App struct {
	Environment string
	HTTPAddr    string
	Database    Database
	RedisURL    string
	Auth        Auth
}

// LoadApp reads and validates the application environment.
func LoadApp() (App, error) {
	app := App{
		Environment: os.Getenv("APP_ENV"),
		HTTPAddr:    os.Getenv("HTTP_ADDR"),
		RedisURL:    os.Getenv("REDIS_URL"),
	}
	if app.Environment == "" {
		app.Environment = "development"
	}
	if app.Environment != "development" && app.Environment != "test" && app.Environment != "production" {
		return App{}, errors.New("APP_ENV must be development, test, or production")
	}
	if app.HTTPAddr == "" {
		app.HTTPAddr = ":8080"
	}
	database, err := loadDatabase("DB_USERNAME", "DB_PASSWORD")
	if err != nil {
		return App{}, err
	}
	app.Database = database
	if strings.TrimSpace(app.RedisURL) == "" {
		return App{}, errors.New("REDIS_URL is required")
	}
	auth, err := LoadAuth()
	if err != nil {
		return App{}, err
	}
	app.Auth = auth

	return app, nil
}

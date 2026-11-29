package config

import (
	"testing"
	"time"
)

func TestDatabaseConfiguration(t *testing.T) {
	for key, value := range map[string]string{
		"DB_HOST": "localhost", "DB_PORT": "5434", "DB_NAME": "aipath", "DB_SSL_MODE": "",
		"DB_USERNAME": "app", "DB_PASSWORD": "app-pass", "REDIS_URL": "redis://localhost:6379",
		"DB_MAX_OPEN_CONNS": "3", "DB_MAX_IDLE_CONNS": "",
		"DB_CONN_MAX_LIFETIME": "1h", "DB_CONN_MAX_IDLE_TIME": "2m",
	} {
		t.Setenv(key, value)
	}

	app, err := LoadApp()
	if err != nil {
		t.Fatal(err)
	}
	database := app.Database
	if database.Username != "app" || database.Port != 5434 || database.SSLMode != "verify-full" {
		t.Fatal("runtime did not load the expected database settings")
	}
	wantPool := DatabasePool{MaxOpen: 3, MaxIdle: 3, MaxLifetime: time.Hour, MaxIdleTime: 2 * time.Minute}
	if database.Pool != wantPool {
		t.Fatalf("pool = %+v, want %+v", database.Pool, wantPool)
	}

	migration, err := LoadMigrationDatabase()
	if err != nil {
		t.Fatal(err)
	}
	if migration.Username != "app" || migration.Password != "app-pass" || migration.Pool != wantPool {
		t.Fatal("migration did not use the application credentials with the configured pool")
	}

	t.Setenv("DB_MAX_IDLE_CONNS", "4")
	if _, err := LoadMigrationDatabase(); err == nil {
		t.Fatal("accepted an idle limit greater than the open limit")
	}
}

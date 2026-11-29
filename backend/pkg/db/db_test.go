package db

import (
	"testing"

	"aipath/backend/config"
)

func TestConnectionConfigPreservesCredentials(t *testing.T) {
	settings := config.Database{
		Host: "::1", Port: 5433, Username: "test@user",
		Password: " !@:/?#% ", Name: "test/db", SSLMode: "disable",
	}
	connection, err := ConnectionConfig(settings)
	if err != nil {
		t.Fatal(err)
	}
	if connection.Host != settings.Host || connection.Port != settings.Port ||
		connection.User != settings.Username || connection.Password != settings.Password ||
		connection.Database != settings.Name {
		t.Fatal("connection settings changed during parsing")
	}
}

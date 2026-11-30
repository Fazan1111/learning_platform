package config

import (
	"encoding/base64"
	"strings"
	"testing"
)

func TestAuthConfiguration(t *testing.T) {
	t.Setenv("AUTH_ENABLED", "true")
	t.Setenv("AUTH_SIGNING_KEY", base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	t.Setenv("PUBLIC_BASE_URL", "https://learn.example.test")
	t.Setenv("FIREBASE_PROJECT_ID", "aipath-test")

	auth, err := LoadAuth()
	if err != nil {
		t.Fatal(err)
	}
	if !auth.Enabled || !auth.SecureCookies || auth.Origin != "https://learn.example.test" ||
		auth.FirebaseProjectID != "aipath-test" {
		t.Fatalf("unexpected auth configuration: %+v", auth)
	}
}

func TestAuthRejectsInsecureProductionOrigin(t *testing.T) {
	t.Setenv("AUTH_ENABLED", "true")
	t.Setenv("AUTH_SIGNING_KEY", base64.RawURLEncoding.EncodeToString([]byte(strings.Repeat("k", 32))))
	t.Setenv("PUBLIC_BASE_URL", "http://localhost:3000")
	t.Setenv("APP_ENV", "production")
	if _, err := LoadAuth(); err == nil {
		t.Fatal("accepted insecure production authentication origin")
	}
}

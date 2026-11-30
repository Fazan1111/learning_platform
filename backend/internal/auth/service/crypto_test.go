package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"
)

func TestPasswordHashAndVerification(t *testing.T) {
	service := &authService{hashing: make(chan struct{}, 1)}
	password := "a sufficiently long passphrase"
	hash, err := service.hashPassword(context.Background(), password)
	if err != nil {
		t.Fatal(err)
	}
	if hash == password || !strings.HasPrefix(hash, passwordHashPrefix) {
		t.Fatal("password was not encoded with the configured Argon2id format")
	}

	matched, err := service.verifyPassword(context.Background(), password, &hash)
	if err != nil || !matched {
		t.Fatalf("valid password did not match: matched=%v err=%v", matched, err)
	}
	matched, err = service.verifyPassword(context.Background(), "a different long passphrase", &hash)
	if err != nil || matched {
		t.Fatalf("invalid password matched: matched=%v err=%v", matched, err)
	}
}

func TestOpaqueTokenValidation(t *testing.T) {
	raw := randomToken()
	first, err := tokenHash(raw)
	if err != nil {
		t.Fatal(err)
	}
	second, err := tokenHash(raw)
	if err != nil || first != second || first == raw {
		t.Fatal("opaque token hashing is not deterministic and one-way")
	}
	for _, invalid := range []string{"", raw + "x", strings.Repeat("!", len(raw))} {
		if _, err := tokenHash(invalid); !errors.Is(err, ErrInvalidToken) {
			t.Fatalf("accepted invalid token %q", invalid)
		}
	}
}

func TestAccessTokenValidation(t *testing.T) {
	service := &authService{signingKey: []byte("0123456789abcdef0123456789abcdef"), issuer: "https://learn.test"}
	now := time.Now().UTC().Add(-time.Second)
	userID, sessionID := randomID(), randomID()
	raw, err := service.accessToken(userID, sessionID, now, now.Add(time.Minute))
	if err != nil {
		t.Fatal(err)
	}
	parsed, err := service.sessionClaims(raw, false)
	if err != nil || parsed.Subject != userID || parsed.SessionID != sessionID {
		t.Fatalf("valid access token was rejected: claims=%+v err=%v", parsed, err)
	}

	other := &authService{signingKey: service.signingKey, issuer: "https://other.test"}
	if _, err := other.sessionClaims(raw, false); !errors.Is(err, ErrAuthentication) {
		t.Fatal("accepted an access token for a different issuer")
	}
}

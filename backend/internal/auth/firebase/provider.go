package firebase

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
)

const keySetURL = "https://www.googleapis.com/service_accounts/v1/jwk/securetoken@system.gserviceaccount.com"

// Identity contains only verified Firebase Google identity claims needed by AIPath.
type Identity struct {
	Subject         string
	Email           string
	Name            string
	AuthenticatedAt time.Time
}

// Provider verifies Firebase ID tokens locally against Google's published signing keys.
type Provider struct {
	verifier *oidc.IDTokenVerifier
}

// NewProvider creates a verifier restricted to one Firebase project.
func NewProvider(projectID string) (*Provider, error) {
	projectID = strings.TrimSpace(projectID)
	if projectID == "" || len(projectID) > 128 || strings.ContainsFunc(projectID, func(value rune) bool {
		return !(value == '-' || value >= 'a' && value <= 'z' || value >= '0' && value <= '9')
	}) {
		return nil, errors.New("FIREBASE_PROJECT_ID is invalid")
	}
	client := &http.Client{Timeout: 8 * time.Second}
	issuer := "https://securetoken.google.com/" + projectID
	keySet := oidc.NewRemoteKeySet(oidc.ClientContext(context.Background(), client), keySetURL)
	return &Provider{verifier: oidc.NewVerifier(issuer, keySet, &oidc.Config{
		ClientID: projectID, SupportedSigningAlgs: []string{oidc.RS256},
	})}, nil
}

// Verify validates a Firebase ID token and requires its identity to come from Google.
func (p *Provider) Verify(ctx context.Context, raw string) (Identity, error) {
	if len(raw) == 0 || len(raw) > 8192 {
		return Identity{}, errors.New("Firebase ID token is invalid")
	}
	verified, err := p.verifier.Verify(ctx, raw)
	if err != nil {
		return Identity{}, errors.New("Firebase ID token verification failed")
	}
	var claims struct {
		Email         string `json:"email"`
		EmailVerified bool   `json:"email_verified"`
		Name          string `json:"name"`
		AuthTime      int64  `json:"auth_time"`
		Firebase      struct {
			SignInProvider string `json:"sign_in_provider"`
		} `json:"firebase"`
	}
	if verified.Claims(&claims) != nil || verified.Subject == "" || claims.Email == "" ||
		!claims.EmailVerified || claims.Firebase.SignInProvider != "google.com" || claims.AuthTime <= 0 {
		return Identity{}, errors.New("Firebase Google identity is invalid")
	}
	return Identity{
		Subject: verified.Subject, Email: claims.Email, Name: claims.Name,
		AuthenticatedAt: time.Unix(claims.AuthTime, 0),
	}, nil
}

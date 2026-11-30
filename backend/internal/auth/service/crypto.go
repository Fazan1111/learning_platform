package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/argon2"
)

const (
	argonMemory        = 19 * 1024
	argonIterations    = 2
	argonParallelism   = 1
	passwordHashPrefix = "$argon2id$v=19$m=19456,t=2,p=1$"
	maxPasswordBytes   = 1024
	tokenBytes         = 32
	accessTTL          = 15 * time.Minute
	sessionTTL         = 30 * 24 * time.Hour
	reauthTTL          = 5 * time.Minute
	jwtAudience        = "aipath-browser"
)

var tokenEncoding = base64.RawURLEncoding

type claims struct {
	SessionID string `json:"sid"`
	jwt.RegisteredClaims
}

func (s *authService) accessToken(userID, sessionID string, now, expires time.Time) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims{
		SessionID: sessionID,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   userID,
			Issuer:    s.issuer,
			Audience:  jwt.ClaimStrings{jwtAudience},
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(expires),
		},
	})
	return token.SignedString(s.signingKey)
}

func (s *authService) sessionClaims(raw string, allowExpired bool) (claims, error) {
	var result claims
	if len(raw) > 1024 || raw == "" {
		return result, ErrAuthentication
	}
	validation := []jwt.ParserOption{
		jwt.WithValidMethods([]string{jwt.SigningMethodHS256.Alg()}),
		jwt.WithIssuer(s.issuer),
		jwt.WithAudience(jwtAudience),
		jwt.WithExpirationRequired(),
	}
	if allowExpired {
		// Logout can revoke using a signed access token whose authorization has already expired.
		validation = append(validation, jwt.WithTimeFunc(func() time.Time { return time.Unix(0, 0) }))
	} else {
		validation = append(validation, jwt.WithIssuedAt())
	}
	_, err := jwt.ParseWithClaims(raw, &result, func(token *jwt.Token) (any, error) {
		return s.signingKey, nil
	}, validation...)
	if err != nil || !validID(result.SessionID) || !validID(result.Subject) || result.IssuedAt == nil ||
		result.ExpiresAt == nil || !result.ExpiresAt.After(result.IssuedAt.Time) || result.IssuedAt.After(time.Now()) {
		return claims{}, ErrAuthentication
	}
	return result, nil
}

// BrowserProof binds browser nonces and rate-limit keys to this deployment.
func (s *authService) BrowserProof(purpose, value string) string {
	mac := hmac.New(sha256.New, s.signingKey)
	mac.Write([]byte("aipath-auth:" + purpose + ":" + value))
	return base64.RawURLEncoding.EncodeToString(mac.Sum(nil))
}

func randomToken() string {
	return tokenEncoding.EncodeToString(randomBytes(tokenBytes))
}

func randomBytes(size int) []byte {
	data := make([]byte, size)
	rand.Read(data)
	return data
}

func tokenHash(raw string) (string, error) {
	if len(raw) != tokenEncoding.EncodedLen(tokenBytes) {
		return "", ErrInvalidToken
	}
	value, err := tokenEncoding.DecodeString(raw)
	if err != nil || len(value) != tokenBytes || tokenEncoding.EncodeToString(value) != raw {
		return "", ErrInvalidToken
	}
	digest := sha256.Sum256(value)
	return hex.EncodeToString(digest[:]), nil
}

func randomID() string {
	bytes := randomBytes(16)
	bytes[6] = bytes[6]&0x0f | 0x40
	bytes[8] = bytes[8]&0x3f | 0x80
	return fmt.Sprintf("%x-%x-%x-%x-%x", bytes[:4], bytes[4:6], bytes[6:8], bytes[8:10], bytes[10:])
}

func validID(value string) bool {
	if len(value) != 36 || value[8] != '-' || value[13] != '-' || value[18] != '-' || value[23] != '-' {
		return false
	}
	raw := strings.ReplaceAll(value, "-", "")
	_, err := hex.DecodeString(raw)
	return len(raw) == 32 && err == nil
}

func validPassword(password string) bool {
	return len(password) <= maxPasswordBytes && utf8.ValidString(password) && utf8.RuneCountInString(password) >= 15
}

func (s *authService) derive(ctx context.Context, password string, salt []byte) ([]byte, error) {
	select {
	case s.hashing <- struct{}{}:
		defer func() { <-s.hashing }()
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	return argon2.IDKey([]byte(password), salt, argonIterations, argonMemory, argonParallelism, 32), nil
}

func (s *authService) hashPassword(ctx context.Context, password string) (string, error) {
	salt := randomBytes(10)
	hash, err := s.derive(ctx, password, salt)
	if err != nil {
		return "", err
	}
	encoding := base64.RawStdEncoding
	return passwordHashPrefix + encoding.EncodeToString(salt) + "$" + encoding.EncodeToString(hash), nil
}

func (s *authService) verifyPassword(ctx context.Context, password string, encoded *string) (bool, error) {
	salt, expected := make([]byte, 10), make([]byte, 32)
	usable := false
	if encoded != nil && strings.HasPrefix(*encoded, passwordHashPrefix) {
		before, after, ok := strings.Cut(strings.TrimPrefix(*encoded, passwordHashPrefix), "$")
		decodedSalt, saltErr := base64.RawStdEncoding.DecodeString(before)
		decodedHash, hashErr := base64.RawStdEncoding.DecodeString(after)
		if ok && saltErr == nil && hashErr == nil && len(decodedSalt) == len(salt) && len(decodedHash) == len(expected) {
			salt, expected, usable = decodedSalt, decodedHash, true
		}
	}
	actual, err := s.derive(ctx, password, salt)
	return usable && subtle.ConstantTimeCompare(expected, actual) == 1, err
}

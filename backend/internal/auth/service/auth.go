package service

import (
	"context"
	"errors"
	"log/slog"
	"net/mail"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"gorm.io/gorm"

	"aipath/backend/internal/auth/model"
	"aipath/backend/internal/auth/repo"
)

const (
	VerificationPurpose = "verify"
	ResetPurpose        = "reset"
	active              = "active"
)

var (
	ErrInvalidInput     = errors.New("invalid auth input")
	ErrInvalidToken     = errors.New("invalid or expired auth token")
	ErrAuthentication   = errors.New("invalid authentication")
	ErrUnverified       = errors.New("email verification required")
	ErrReauthRequired   = errors.New("recent authentication required")
	ErrAccountCollision = errors.New("existing account requires authenticated linking")
)

// Mailer sends an opaque token for the requested authentication purpose.
type Mailer interface {
	SendAuthToken(ctx context.Context, recipient, purpose, token, locale string) error
}

type Profile struct {
	ID          string `json:"id"`
	Email       string `json:"email"`
	DisplayName string `json:"displayName"`
	Locale      string `json:"locale"`
}

type Session struct {
	Profile          Profile
	AccessToken      string
	RefreshToken     string
	AccessExpiresAt  time.Time
	RefreshExpiresAt time.Time
}

// AuthService defines authentication, session, and account use cases used by HTTP handlers.
type AuthService interface {
	BrowserProof(string, string) string
	Register(context.Context, string, string, string, string) error
	VerifyEmail(context.Context, string, string) error
	ResendVerification(context.Context, string) error
	ForgotPassword(context.Context, string) error
	ResetPassword(context.Context, string, string) error
	Login(context.Context, string, string) (Session, error)
	Refresh(context.Context, string) (Session, error)
	Logout(context.Context, string) error
	Profile(context.Context, string) (Profile, error)
	UpdateProfile(context.Context, string, *string, *string) (Profile, error)
	Reauthenticate(context.Context, string, string) error
	DeleteAccount(context.Context, string) error
	ActorSessionID(context.Context, string, bool) (string, error)
	SignInFirebaseGoogle(context.Context, string, string, string, string) (Session, error)
	CompleteFirebaseGoogleAction(context.Context, string, string, string, string) error
}

type authService struct {
	store      repo.AuthRepository
	signingKey []byte
	issuer     string
	mailer     Mailer
	hashing    chan struct{}
	mailSlots  chan struct{}
}

var _ AuthService = (*authService)(nil)

// NewAuthService constructs the authentication service.
func NewAuthService(db *gorm.DB, signingKey []byte, issuer string, mailer Mailer) AuthService {
	return &authService{
		store: repo.NewAuthRepository(db), signingKey: append([]byte{}, signingKey...), issuer: issuer, mailer: mailer,
		hashing: make(chan struct{}, 4), mailSlots: make(chan struct{}, 8),
	}
}

func (s *authService) Register(ctx context.Context, email, password, displayName, locale string) error {
	email, err := NormalizeEmail(email)
	if err != nil || !validDisplayName(displayName) || !validPassword(password) {
		return ErrInvalidInput
	}
	locale, err = normalizeLocale(locale)
	if err != nil {
		return err
	}
	passwordHash, err := s.hashPassword(ctx, password)
	if err != nil {
		return err
	}
	user := model.User{
		NormalizedEmail: email, DisplayName: strings.TrimSpace(displayName),
		PasswordHash: &passwordHash, Locale: locale, Status: active,
	}
	var raw string
	err = s.store.WithContext(ctx).Transaction(func(tx repo.AuthRepository) error {
		created, err := tx.CreateUser(&user)
		if err != nil || !created {
			return err
		}
		raw, err = createEmailToken(tx, user.ID, VerificationPurpose, time.Now().UTC())
		return err
	})
	if err == nil {
		s.send(user, VerificationPurpose, raw)
	}
	return err
}

func (s *authService) ResendVerification(ctx context.Context, email string) error {
	return s.issueEmailToken(ctx, email, VerificationPurpose)
}

func (s *authService) ForgotPassword(ctx context.Context, email string) error {
	return s.issueEmailToken(ctx, email, ResetPurpose)
}

func (s *authService) issueEmailToken(ctx context.Context, address, purpose string) error {
	email, err := NormalizeEmail(address)
	if err != nil {
		return err
	}
	store := s.store.WithContext(ctx)
	user, err := store.UserByEmail(email)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil
	}
	if err != nil {
		return err
	}

	var raw string
	err = store.Transaction(func(tx repo.AuthRepository) error {
		current, err := tx.LockUser(user.ID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		verified := current.EmailVerifiedAt != nil
		if current.Status != active || current.PasswordHash == nil || purpose == VerificationPurpose && verified {
			return nil
		}
		raw, err = createEmailToken(tx, current.ID, purpose, time.Now().UTC())
		return err
	})
	if err == nil {
		s.send(user, purpose, raw)
	}
	return err
}

func (s *authService) VerifyEmail(ctx context.Context, raw, password string) error {
	if len(password) > maxPasswordBytes || password == "" {
		return ErrInvalidInput
	}
	return s.consumeEmailToken(
		ctx, raw, VerificationPurpose, func(tx repo.AuthRepository, user model.User, now time.Time) error {
			if user.EmailVerifiedAt != nil {
				return ErrInvalidToken
			}
			match, err := s.verifyPassword(ctx, password, user.PasswordHash)
			if err != nil {
				return err
			}
			if !match {
				return ErrInvalidToken
			}
			return tx.UpdateUser(user.ID, map[string]any{"email_verified_at": now})
		},
	)
}

func (s *authService) ResetPassword(ctx context.Context, raw, password string) error {
	if !validPassword(password) {
		return ErrInvalidInput
	}
	return s.consumeEmailToken(ctx, raw, ResetPurpose, func(
		tx repo.AuthRepository, user model.User, now time.Time,
	) error {
		if user.PasswordHash == nil {
			return ErrInvalidToken
		}
		passwordHash, err := s.hashPassword(ctx, password)
		if err != nil {
			return err
		}
		changes := map[string]any{"password_hash": passwordHash}
		if user.EmailVerifiedAt == nil {
			// A mailbox holder can recover an address that someone else registered before them.
			changes["email_verified_at"] = now
			if err := tx.ConsumeUserTokens(user.ID, VerificationPurpose, now); err != nil {
				return err
			}
		}
		if err := tx.UpdateUser(user.ID, changes); err != nil {
			return err
		}
		return tx.RevokeUserSessions(user.ID, now)
	})
}

func (s *authService) consumeEmailToken(
	ctx context.Context,
	raw, purpose string,
	consume func(repo.AuthRepository, model.User, time.Time) error,
) error {
	hash, err := tokenHash(raw)
	if err != nil {
		return err
	}
	store := s.store.WithContext(ctx)
	token, err := store.TokenByHash(hash, purpose)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrInvalidToken
	}
	if err != nil {
		return err
	}

	return store.Transaction(func(tx repo.AuthRepository) error {
		user, err := tx.LockUser(token.UserID)
		if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && user.Status != active) {
			return ErrInvalidToken
		}
		if err != nil {
			return err
		}
		current, err := tx.TokenByHash(hash, purpose)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvalidToken
		}
		if err != nil {
			return err
		}
		now := time.Now().UTC()
		if current.ConsumedAt != nil || !now.Before(current.ExpiresAt) {
			return ErrInvalidToken
		}
		if err := consume(tx, user, now); err != nil {
			return err
		}
		return tx.ConsumeUserTokens(user.ID, purpose, now)
	})
}

func createEmailToken(tx repo.AuthRepository, userID, purpose string, now time.Time) (string, error) {
	raw := randomToken()
	hash, err := tokenHash(raw)
	if err != nil {
		return "", err
	}
	ttl := 30 * time.Minute
	if purpose == VerificationPurpose {
		ttl = 2 * time.Hour
	}
	return raw, tx.CreateToken(&model.AuthToken{
		UserID: userID, Purpose: purpose, TokenHash: hash, ExpiresAt: now.Add(ttl),
	})
}

func (s *authService) send(user model.User, purpose, token string) {
	if token == "" || s.mailer == nil {
		return
	}
	select {
	case s.mailSlots <- struct{}{}:
	default:
		slog.Warn("authentication mail capacity exceeded", "purpose", purpose)
		return
	}

	go func() {
		defer func() { <-s.mailSlots }()
		ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
		defer cancel()
		if err := s.mailer.SendAuthToken(ctx, user.NormalizedEmail, purpose, token, user.Locale); err != nil {
			slog.Warn("authentication mail failed", "purpose", purpose)
		}
	}()
}

func NormalizeEmail(value string) (string, error) {
	value = strings.TrimSpace(value)
	if len(value) > 254 || strings.ContainsFunc(value, func(r rune) bool { return r <= 32 || r >= 127 }) {
		return "", ErrInvalidInput
	}
	address, err := mail.ParseAddress(value)
	if err != nil || address.Name != "" || address.Address != value {
		return "", ErrInvalidInput
	}
	return strings.ToLower(value), nil
}

func normalizeLocale(value string) (string, error) {
	if value == "" {
		return "en", nil
	}
	switch value {
	case "en", "km", "ms", "ar":
		return value, nil
	default:
		return "", ErrInvalidInput
	}
}

func validDisplayName(name string) bool {
	name = strings.TrimSpace(name)
	return len(name) > 0 && len(name) <= 256 && utf8.ValidString(name) && !strings.ContainsFunc(name, unicode.IsControl)
}

func profile(user model.User) Profile {
	return Profile{ID: user.ID, Email: user.NormalizedEmail, DisplayName: user.DisplayName, Locale: user.Locale}
}

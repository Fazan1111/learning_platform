package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gorm.io/gorm"

	"aipath/backend/internal/auth/model"
	"aipath/backend/internal/auth/repo"
)

func (s *authService) Login(ctx context.Context, address, password string) (Session, error) {
	email, err := NormalizeEmail(address)
	if err != nil || password == "" || len(password) > maxPasswordBytes {
		return Session{}, ErrAuthentication
	}
	store := s.store.WithContext(ctx)
	user, err := store.UserByEmail(email)
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return Session{}, err
	}
	matches, err := s.verifyPassword(ctx, password, user.PasswordHash)
	if err != nil {
		return Session{}, err
	}
	if !matches || user.Status != active {
		return Session{}, ErrAuthentication
	}
	if user.EmailVerifiedAt == nil {
		return Session{}, ErrUnverified
	}

	var session Session
	err = store.Transaction(func(tx repo.AuthRepository) error {
		current, err := tx.LockUser(user.ID)
		if err := requireVerified(current, err); err != nil {
			return err
		}
		if current.PasswordHash == nil || *current.PasswordHash != *user.PasswordHash {
			return ErrAuthentication
		}
		session, _, err = s.newSession(tx, current, randomID(), time.Time{}, nil)
		return err
	})
	return session, err
}

// Refresh rotates an opaque token and revokes the family if a rotated token is presented again.
func (s *authService) Refresh(ctx context.Context, raw string) (Session, error) {
	hash, err := tokenHash(raw)
	if err != nil {
		return Session{}, ErrAuthentication
	}
	store := s.store.WithContext(ctx)
	candidate, err := store.SessionByHash(hash)
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return Session{}, ErrAuthentication
	}
	if err != nil {
		return Session{}, err
	}

	var session Session
	var replay bool
	err = store.Transaction(func(tx repo.AuthRepository) error {
		// All auth state writes take the user lock first, including reset, logout and deletion.
		user, err := tx.LockUser(candidate.UserID)
		if err := requireVerified(user, err); err != nil {
			return err
		}
		current, err := tx.SessionByHash(hash)
		if err != nil {
			return authReadError(err)
		}
		now := time.Now().UTC()
		if !now.Before(current.ExpiresAt) {
			return ErrAuthentication
		}
		if current.ReplacedBy != nil {
			replay = true
			return tx.RevokeFamily(user.ID, current.FamilyID, now)
		}
		if current.RevokedAt != nil {
			return ErrAuthentication
		}
		var replacementID string
		session, replacementID, err = s.newSession(
			tx, user, current.FamilyID, current.ExpiresAt, current.ReauthenticatedAt,
		)
		if err != nil {
			return err
		}
		return tx.UpdateSession(current.ID, map[string]any{"revoked_at": now, "replaced_by": replacementID})
	})
	if err == nil && replay {
		return Session{}, ErrAuthentication
	}
	return session, err
}

func (s *authService) Logout(ctx context.Context, token string) error {
	parsed, err := s.sessionClaims(token, true)
	if err != nil {
		// Clearing the client cookies is still useful after expiry or a prior logout.
		return nil
	}
	return s.store.WithContext(ctx).Transaction(func(tx repo.AuthRepository) error {
		_, err := tx.LockUser(parsed.Subject)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		session, err := tx.SessionByID(parsed.SessionID)
		if errors.Is(err, gorm.ErrRecordNotFound) || (err == nil && session.UserID != parsed.Subject) {
			return nil
		}
		if err != nil {
			return err
		}
		// Revoking the family also covers a refresh that raced logout on this access token.
		return tx.RevokeFamily(parsed.Subject, session.FamilyID, time.Now().UTC())
	})
}

func (s *authService) Profile(ctx context.Context, token string) (Profile, error) {
	user, _, err := s.actor(ctx, token, false)
	return profile(user), err
}

func (s *authService) UpdateProfile(ctx context.Context, token string, name, locale *string) (Profile, error) {
	changes := make(map[string]any, 2)
	if name != nil {
		if !validDisplayName(*name) {
			return Profile{}, ErrInvalidInput
		}
		changes["display_name"] = strings.TrimSpace(*name)
	}
	if locale != nil {
		value, err := normalizeLocale(*locale)
		if err != nil || *locale == "" {
			return Profile{}, ErrInvalidInput
		}
		changes["locale"] = value
	}
	if len(changes) == 0 {
		return Profile{}, ErrInvalidInput
	}

	var result Profile
	err := s.withActor(ctx, token, false, func(tx repo.AuthRepository, user model.User, _ model.Session) error {
		if err := tx.UpdateUser(user.ID, changes); err != nil {
			return err
		}
		user, err := tx.UserByID(user.ID)
		result = profile(user)
		return err
	})
	return result, err
}

func (s *authService) Reauthenticate(ctx context.Context, token, password string) error {
	if password == "" || len(password) > maxPasswordBytes {
		return ErrAuthentication
	}
	return s.withActor(ctx, token, false, func(
		tx repo.AuthRepository, user model.User, session model.Session,
	) error {
		matches, err := s.verifyPassword(ctx, password, user.PasswordHash)
		if err != nil {
			return err
		}
		if !matches {
			return ErrAuthentication
		}
		return tx.UpdateSession(session.ID, map[string]any{"reauthenticated_at": time.Now().UTC()})
	})
}

func (s *authService) DeleteAccount(ctx context.Context, token string) error {
	return s.withActor(ctx, token, true, func(tx repo.AuthRepository, user model.User, _ model.Session) error {
		return tx.DeleteUser(user.ID)
	})
}

func (s *authService) ActorSessionID(ctx context.Context, token string, reauthRequired bool) (string, error) {
	_, session, err := s.actor(ctx, token, reauthRequired)
	return session.ID, err
}

func (s *authService) actor(ctx context.Context, raw string, reauth bool) (model.User, model.Session, error) {
	parsed, err := s.sessionClaims(raw, false)
	if err != nil {
		return model.User{}, model.Session{}, err
	}
	store := s.store.WithContext(ctx)
	user, err := store.UserByID(parsed.Subject)
	if err := requireVerified(user, err); err != nil {
		return model.User{}, model.Session{}, err
	}
	session, err := activeSession(store, parsed.SessionID, user.ID, reauth)
	return user, session, err
}

func (s *authService) withActor(
	ctx context.Context, raw string, reauth bool, use func(repo.AuthRepository, model.User, model.Session) error,
) error {
	parsed, err := s.sessionClaims(raw, false)
	if err != nil {
		return err
	}
	return s.store.WithContext(ctx).Transaction(func(tx repo.AuthRepository) error {
		user, err := tx.LockUser(parsed.Subject)
		if err := requireVerified(user, err); err != nil {
			return err
		}
		session, err := activeSession(tx, parsed.SessionID, user.ID, reauth)
		if err != nil {
			return err
		}
		return use(tx, user, session)
	})
}

func activeSession(store repo.AuthRepository, sessionID, userID string, reauth bool) (model.Session, error) {
	now := time.Now().UTC()
	session, err := store.SessionByID(sessionID)
	if err != nil {
		return model.Session{}, authReadError(err)
	}
	if session.UserID != userID || session.RevokedAt != nil || !now.Before(session.ExpiresAt) {
		return model.Session{}, ErrAuthentication
	}
	if reauth && (session.ReauthenticatedAt == nil || !now.Before(session.ReauthenticatedAt.Add(reauthTTL))) {
		return model.Session{}, ErrReauthRequired
	}
	return session, nil
}

func (s *authService) newSession(
	tx repo.AuthRepository, user model.User, familyID string, familyExpiry time.Time, reauthenticatedAt *time.Time,
) (Session, string, error) {
	now := time.Now().UTC()
	if familyExpiry.IsZero() {
		familyExpiry = now.Add(sessionTTL)
	}
	raw := randomToken()
	hash, err := tokenHash(raw)
	if err != nil {
		return Session{}, "", err
	}
	row := model.Session{
		UserID: user.ID, FamilyID: familyID,
		RefreshTokenHash: hash, ExpiresAt: familyExpiry, ReauthenticatedAt: reauthenticatedAt,
	}
	if err := tx.CreateSession(&row); err != nil {
		return Session{}, "", err
	}
	accessExpiry := now.Add(accessTTL)
	if familyExpiry.Before(accessExpiry) {
		accessExpiry = familyExpiry
	}
	access, err := s.accessToken(user.ID, row.ID, now, accessExpiry)
	return Session{
		Profile: profile(user), AccessToken: access, RefreshToken: raw,
		AccessExpiresAt: accessExpiry, RefreshExpiresAt: familyExpiry,
	}, row.ID, err
}

func requireVerified(user model.User, err error) error {
	if err != nil {
		return authReadError(err)
	}
	if user.Status != active {
		return ErrAuthentication
	}
	if user.EmailVerifiedAt == nil {
		return ErrUnverified
	}
	return nil
}

func authReadError(err error) error {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return ErrAuthentication
	}
	return err
}

func isUniqueViolation(err error) bool {
	var pgError *pgconn.PgError
	return errors.As(err, &pgError) && pgError.Code == "23505"
}

package service

import (
	"context"
	"errors"
	"strings"
	"time"

	"gorm.io/gorm"

	"aipath/backend/internal/auth/model"
	"aipath/backend/internal/auth/repo"
)

const (
	FirebaseIntentReauth = "reauth"
	FirebaseIntentLink   = "link"
)

// SignInFirebaseGoogle starts a session using claims verified by the Firebase boundary.
func (s *authService) SignInFirebaseGoogle(
	ctx context.Context, subject, email, displayName, locale string,
) (Session, error) {
	email, err := NormalizeEmail(email)
	if err != nil || !validProviderSubject(subject) {
		return Session{}, ErrInvalidInput
	}
	locale, err = normalizeLocale(locale)
	if err != nil {
		return Session{}, err
	}
	if !validDisplayName(displayName) {
		displayName = "Google user"
	}

	var session Session
	err = s.store.WithContext(ctx).Transaction(func(tx repo.AuthRepository) error {
		identity, err := tx.FirebaseGoogleIdentity(subject)
		if err == nil {
			user, err := tx.LockUser(identity.UserID)
			if err := requireVerified(user, err); err != nil {
				return err
			}
			session, _, err = s.newSession(tx, user, randomID(), time.Time{}, nil)
			return err
		}
		if !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}

		now := time.Now().UTC()
		user := model.User{
			NormalizedEmail: email, DisplayName: strings.TrimSpace(displayName), EmailVerifiedAt: &now,
			Locale: locale, Status: active,
		}
		created, err := tx.CreateUser(&user)
		if err != nil {
			return err
		}
		if !created {
			return ErrAccountCollision
		}
		if err := tx.CreateIdentity(&model.AuthIdentity{
			UserID: user.ID, Provider: "firebase-google", ProviderSubject: subject,
		}); err != nil {
			return err
		}
		session, _, err = s.newSession(tx, user, randomID(), time.Time{}, nil)
		return err
	})
	if isUniqueViolation(err) {
		err = ErrAccountCollision
	}
	return session, err
}

// CompleteFirebaseGoogleAction links or reauthenticates an active AIPath session.
func (s *authService) CompleteFirebaseGoogleAction(
	ctx context.Context, sessionID, intent, subject, email string,
) error {
	if !validID(sessionID) || !validProviderSubject(subject) ||
		(intent != FirebaseIntentReauth && intent != FirebaseIntentLink) {
		return ErrInvalidInput
	}
	email, err := NormalizeEmail(email)
	if err != nil {
		return err
	}
	store := s.store.WithContext(ctx)
	candidate, err := store.SessionByID(sessionID)
	if err != nil {
		return authReadError(err)
	}

	err = store.Transaction(func(tx repo.AuthRepository) error {
		user, err := tx.LockUser(candidate.UserID)
		if err := requireVerified(user, err); err != nil {
			return err
		}
		if _, err := activeSession(tx, sessionID, user.ID, intent == FirebaseIntentLink); err != nil {
			return err
		}
		identity, err := tx.FirebaseGoogleIdentity(subject)
		if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
			return err
		}
		if intent == FirebaseIntentReauth {
			if err != nil || identity.UserID != user.ID {
				return ErrAuthentication
			}
			return tx.UpdateSession(sessionID, map[string]any{"reauthenticated_at": time.Now().UTC()})
		}
		if email != user.NormalizedEmail || (err == nil && identity.UserID != user.ID) {
			return ErrAccountCollision
		}
		if err == nil {
			return nil
		}
		return tx.CreateIdentity(&model.AuthIdentity{
			UserID: user.ID, Provider: "firebase-google", ProviderSubject: subject,
		})
	})
	if isUniqueViolation(err) {
		return ErrAccountCollision
	}
	return err
}

func validProviderSubject(subject string) bool {
	return len(subject) > 0 && len(subject) <= 255 &&
		!strings.ContainsFunc(subject, func(value rune) bool { return value <= 32 || value >= 127 })
}

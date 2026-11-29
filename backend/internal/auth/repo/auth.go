package repo

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aipath/backend/internal/auth/model"
)

type Store struct {
	db *gorm.DB
}

func New(db *gorm.DB) Store { return Store{db: db} }

func (s Store) WithContext(ctx context.Context) Store {
	return New(s.db.WithContext(ctx))
}

func (s Store) Transaction(run func(Store) error) error {
	return s.db.Transaction(func(tx *gorm.DB) error { return run(New(tx)) })
}

func (s Store) UserByEmail(email string) (model.User, error) {
	return take[model.User](s.db, "normalized_email = ?", email)
}

func (s Store) UserByID(id string) (model.User, error) {
	return take[model.User](s.db, "id = ?", id)
}

func (s Store) LockUser(id string) (model.User, error) {
	return take[model.User](s.db.Clauses(clause.Locking{Strength: "UPDATE"}), "id = ?", id)
}

func (s Store) CreateUser(user *model.User) (bool, error) {
	result := s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "normalized_email"}},
		DoNothing: true,
	}).Create(user)
	return result.RowsAffected == 1, result.Error
}

func (s Store) UpdateUser(id string, changes map[string]any) error {
	return s.db.Model(&model.User{}).Where("id = ?", id).Updates(changes).Error
}

func (s Store) DeleteUser(id string) error {
	return s.db.Where("id = ?", id).Delete(&model.User{}).Error
}

func (s Store) TokenByHash(hash, purpose string) (model.AuthToken, error) {
	return take[model.AuthToken](s.db, "token_hash = ? AND purpose = ?", hash, purpose)
}

func (s Store) CreateToken(token *model.AuthToken) error {
	return s.db.Omit(clause.Associations).Create(token).Error
}

func (s Store) ConsumeUserTokens(userID, purpose string, now time.Time) error {
	return s.db.Model(&model.AuthToken{}).
		Where("user_id = ? AND purpose = ? AND consumed_at IS NULL", userID, purpose).
		Update("consumed_at", now).Error
}

func (s Store) SessionByID(id string) (model.Session, error) {
	return take[model.Session](s.db, "id = ?", id)
}

func (s Store) SessionByHash(hash string) (model.Session, error) {
	return take[model.Session](s.db, "refresh_token_hash = ?", hash)
}

func (s Store) CreateSession(session *model.Session) error {
	return s.db.Omit(clause.Associations).Create(session).Error
}

func (s Store) UpdateSession(id string, changes map[string]any) error {
	return s.db.Model(&model.Session{}).Where("id = ?", id).Updates(changes).Error
}

func (s Store) RevokeFamily(userID, familyID string, now time.Time) error {
	return s.db.Model(&model.Session{}).Where("user_id = ? AND family_id = ? AND revoked_at IS NULL", userID, familyID).
		Update("revoked_at", now).Error
}

func (s Store) RevokeUserSessions(userID string, now time.Time) error {
	return s.db.Model(&model.Session{}).Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", now).Error
}

func (s Store) FirebaseGoogleIdentity(subject string) (model.AuthIdentity, error) {
	return take[model.AuthIdentity](s.db, "provider = 'firebase-google' AND provider_subject = ?", subject)
}

func (s Store) CreateIdentity(identity *model.AuthIdentity) error {
	return s.db.Omit(clause.Associations).Create(identity).Error
}

func take[T any](db *gorm.DB, predicate string, args ...any) (T, error) {
	var result T
	err := db.Where(predicate, args...).Take(&result).Error
	return result, err
}

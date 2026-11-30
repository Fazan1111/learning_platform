package repo

import (
	"context"
	"time"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"aipath/backend/internal/auth/model"
)

// AuthRepository defines persistence operations for authentication and account use cases.
type AuthRepository interface {
	WithContext(context.Context) AuthRepository
	Transaction(func(AuthRepository) error) error
	UserByEmail(string) (model.User, error)
	UserByID(string) (model.User, error)
	LockUser(string) (model.User, error)
	CreateUser(*model.User) (bool, error)
	UpdateUser(string, map[string]any) error
	DeleteUser(string) error
	TokenByHash(string, string) (model.AuthToken, error)
	CreateToken(*model.AuthToken) error
	ConsumeUserTokens(string, string, time.Time) error
	SessionByID(string) (model.Session, error)
	SessionByHash(string) (model.Session, error)
	CreateSession(*model.Session) error
	UpdateSession(string, map[string]any) error
	RevokeFamily(string, string, time.Time) error
	RevokeUserSessions(string, time.Time) error
	FirebaseGoogleIdentity(string) (model.AuthIdentity, error)
	CreateIdentity(*model.AuthIdentity) error
}

type authRepository struct {
	db *gorm.DB
}

var _ AuthRepository = (*authRepository)(nil)

// NewAuthRepository creates a PostgreSQL-backed authentication repository.
func NewAuthRepository(db *gorm.DB) AuthRepository { return &authRepository{db: db} }

func (s *authRepository) WithContext(ctx context.Context) AuthRepository {
	return NewAuthRepository(s.db.WithContext(ctx))
}

func (s *authRepository) Transaction(run func(AuthRepository) error) error {
	return s.db.Transaction(func(tx *gorm.DB) error { return run(NewAuthRepository(tx)) })
}

func (s *authRepository) UserByEmail(email string) (model.User, error) {
	return findOne[model.User](s.db, "normalized_email = ?", email)
}

func (s *authRepository) UserByID(id string) (model.User, error) {
	return findOne[model.User](s.db, "id = ?", id)
}

func (s *authRepository) LockUser(id string) (model.User, error) {
	return findOne[model.User](s.db.Clauses(clause.Locking{Strength: "UPDATE"}), "id = ?", id)
}

func (s *authRepository) CreateUser(user *model.User) (bool, error) {
	result := s.db.Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "normalized_email"}},
		DoNothing: true,
	}).Create(user)
	return result.RowsAffected == 1, result.Error
}

func (s *authRepository) UpdateUser(id string, changes map[string]any) error {
	return s.db.Model(&model.User{}).Where("id = ?", id).Updates(changes).Error
}

func (s *authRepository) DeleteUser(id string) error {
	return s.db.Where("id = ?", id).Delete(&model.User{}).Error
}

func (s *authRepository) TokenByHash(hash, purpose string) (model.AuthToken, error) {
	return findOne[model.AuthToken](s.db, "token_hash = ? AND purpose = ?", hash, purpose)
}

func (s *authRepository) CreateToken(token *model.AuthToken) error {
	return s.db.Omit(clause.Associations).Create(token).Error
}

func (s *authRepository) ConsumeUserTokens(userID, purpose string, now time.Time) error {
	return s.db.Model(&model.AuthToken{}).
		Where("user_id = ? AND purpose = ? AND consumed_at IS NULL", userID, purpose).
		Update("consumed_at", now).Error
}

func (s *authRepository) SessionByID(id string) (model.Session, error) {
	return findOne[model.Session](s.db, "id = ?", id)
}

func (s *authRepository) SessionByHash(hash string) (model.Session, error) {
	return findOne[model.Session](s.db, "refresh_token_hash = ?", hash)
}

func (s *authRepository) CreateSession(session *model.Session) error {
	return s.db.Omit(clause.Associations).Create(session).Error
}

func (s *authRepository) UpdateSession(id string, changes map[string]any) error {
	return s.db.Model(&model.Session{}).Where("id = ?", id).Updates(changes).Error
}

func (s *authRepository) RevokeFamily(userID, familyID string, now time.Time) error {
	return s.db.Model(&model.Session{}).Where("user_id = ? AND family_id = ? AND revoked_at IS NULL", userID, familyID).
		Update("revoked_at", now).Error
}

func (s *authRepository) RevokeUserSessions(userID string, now time.Time) error {
	return s.db.Model(&model.Session{}).Where("user_id = ? AND revoked_at IS NULL", userID).
		Update("revoked_at", now).Error
}

func (s *authRepository) FirebaseGoogleIdentity(subject string) (model.AuthIdentity, error) {
	return findOne[model.AuthIdentity](s.db, "provider = 'firebase-google' AND provider_subject = ?", subject)
}

func (s *authRepository) CreateIdentity(identity *model.AuthIdentity) error {
	return s.db.Omit(clause.Associations).Create(identity).Error
}

func findOne[T any](db *gorm.DB, predicate string, arguments ...any) (T, error) {
	var result T
	err := db.Where(predicate, arguments...).Take(&result).Error
	return result, err
}

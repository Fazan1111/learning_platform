package model

import (
	"time"

	"aipath/backend/shared/base"
)

type User struct {
	base.Model

	NormalizedEmail string `gorm:"not null;unique"`
	DisplayName     string `gorm:"not null"`
	PasswordHash    *string
	EmailVerifiedAt *time.Time `gorm:"type:timestamptz"`
	Locale          string     `gorm:"not null;check:users_locale_check,locale IN ('en','km','ms','ar')"`
	Status          string     `gorm:"not null;check:users_status_check,status IN ('active','disabled')"`
}

type AuthIdentity struct {
	base.Model

	UserID          string `gorm:"type:uuid;not null;uniqueIndex:identity_user_provider"`
	Provider        string `gorm:"not null;uniqueIndex:identity_subject;uniqueIndex:identity_user_provider"`
	ProviderSubject string `gorm:"not null;uniqueIndex:identity_subject"`
	User            User   `gorm:"foreignKey:UserID;constraint:auth_identities_user_fk,OnDelete:CASCADE"`
}

type Session struct {
	base.Model

	UserID            string     `gorm:"type:uuid;not null;index"`
	RefreshTokenHash  string     `gorm:"not null;unique"`
	FamilyID          string     `gorm:"type:uuid;not null;index"`
	ExpiresAt         time.Time  `gorm:"type:timestamptz;not null;index"`
	RevokedAt         *time.Time `gorm:"type:timestamptz"`
	ReplacedBy        *string    `gorm:"type:uuid"`
	ReauthenticatedAt *time.Time `gorm:"type:timestamptz"`
	User              User       `gorm:"foreignKey:UserID;constraint:sessions_user_fk,OnDelete:CASCADE"`
}

type AuthToken struct {
	base.Model

	UserID     string     `gorm:"type:uuid;not null;index:auth_tokens_user_purpose"`
	Purpose    string     `gorm:"not null;index:auth_tokens_user_purpose;check:,purpose IN ('verify','reset')"`
	TokenHash  string     `gorm:"not null;unique"`
	ExpiresAt  time.Time  `gorm:"type:timestamptz;not null;index"`
	ConsumedAt *time.Time `gorm:"type:timestamptz"`
	User       User       `gorm:"foreignKey:UserID;constraint:auth_tokens_user_fk,OnDelete:CASCADE"`
}

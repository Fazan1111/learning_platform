// Package dto defines authentication request bodies used by handlers and Swagger.
package dto

// RegisterRequest creates an email/password account.
type RegisterRequest struct {
	Email       string `json:"email" example:"learner@example.com"`
	Password    string `json:"password" example:"secure-passphrase"`
	DisplayName string `json:"displayName" example:"AI Learner"`
	Locale      string `json:"locale" example:"en" enums:"en,km,ms,ar"`
}

// PasswordTokenRequest verifies an emailed token with the account password.
type PasswordTokenRequest struct {
	Token    string `json:"token" example:"email-token"`
	Password string `json:"password" example:"secure-passphrase"`
}

// EmailRequest identifies an account without revealing whether it exists.
type EmailRequest struct {
	Email string `json:"email" example:"learner@example.com"`
}

// LoginRequest starts an authenticated browser session.
type LoginRequest struct {
	Email    string `json:"email" example:"learner@example.com"`
	Password string `json:"password" example:"secure-passphrase"`
}

// FirebaseRequest exchanges a Firebase ID token.
type FirebaseRequest struct {
	IDToken string `json:"idToken" example:"firebase-id-token"`
	Intent  string `json:"intent" example:"signin" enums:"signin,link,reauth"`
	Locale  string `json:"locale" example:"en" enums:"en,km,ms,ar"`
}

// ReauthenticateRequest confirms the current password.
type ReauthenticateRequest struct {
	Password string `json:"password" example:"secure-passphrase"`
}

// ProfileUpdateRequest changes optional profile fields.
type ProfileUpdateRequest struct {
	DisplayName *string `json:"displayName" example:"AI Learner"`
	Locale      *string `json:"locale" example:"km" enums:"en,km,ms,ar"`
}

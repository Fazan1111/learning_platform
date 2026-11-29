package handler

import (
	"aipath/backend/internal/auth/dto"
	"aipath/backend/internal/auth/service"
	"aipath/backend/pkg/response"
)

var _, _ = dto.RegisterRequest{}, service.Profile{}

// issueCSRFDocs documents browser CSRF proof creation.
//
//	@Summary	Issue a browser CSRF proof
//	@Tags		Authentication
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=CSRFResponse}
//	@Router		/api/v1/auth/csrf [get]
func issueCSRFDocs() { _ = response.SuccessRes{} }

// registerDocs documents registration.
//
//	@Summary	Register with email and password
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.RegisterRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/register [post]
func registerDocs() { _ = response.SuccessRes{} }

// verifyEmailDocs documents email verification.
//
//	@Summary	Verify an email address
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.PasswordTokenRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/verify-email [post]
func verifyEmailDocs() { _ = response.SuccessRes{} }

// resendVerificationDocs documents resending verification.
//
//	@Summary	Resend email verification
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.EmailRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/resend-verification [post]
func resendVerificationDocs() { _ = response.SuccessRes{} }

// loginDocs documents email login.
//
//	@Summary	Sign in with email and password
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.LoginRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes{data=service.Profile}
//	@Router		/api/v1/auth/login [post]
func loginDocs() { _ = response.SuccessRes{} }

// firebaseDocs documents Firebase authentication.
//
//	@Summary	Authenticate with Firebase
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.FirebaseRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/firebase [post]
func firebaseDocs() { _ = response.SuccessRes{} }

// refreshDocs documents session rotation.
//
//	@Summary	Refresh the browser session
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		object	false	"Optional empty body"
//	@Success	200		{object}	response.SuccessRes{data=service.Profile}
//	@Router		/api/v1/auth/refresh [post]
func refreshDocs() { _ = response.SuccessRes{} }

// logoutDocs documents session revocation.
//
//	@Summary	Sign out
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		object	false	"Optional empty body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/logout [post]
func logoutDocs() { _ = response.SuccessRes{} }

// forgotPasswordDocs documents password recovery.
//
//	@Summary	Request password recovery
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.EmailRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/forgot-password [post]
func forgotPasswordDocs() { _ = response.SuccessRes{} }

// resetPasswordDocs documents password reset.
//
//	@Summary	Reset a password
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.PasswordTokenRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/reset-password [post]
func resetPasswordDocs() { _ = response.SuccessRes{} }

// reauthenticateDocs documents recent authentication proof.
//
//	@Summary	Confirm recent authentication
//	@Tags		Authentication
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.ReauthenticateRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes
//	@Router		/api/v1/auth/reauth [post]
func reauthenticateDocs() { _ = response.SuccessRes{} }

// profileDocs documents profile retrieval.
//
//	@Summary	Get the learner profile
//	@Tags		Profile
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes{data=service.Profile}
//	@Router		/api/v1/me [get]
func profileDocs() { _ = response.SuccessRes{} }

// updateProfileDocs documents profile updates.
//
//	@Summary	Update the learner profile
//	@Tags		Profile
//	@Accept		json
//	@Produce	json
//	@Param		request	body		dto.ProfileUpdateRequest	true	"Request body"
//	@Success	200		{object}	response.SuccessRes{data=service.Profile}
//	@Router		/api/v1/me [patch]
func updateProfileDocs() { _ = response.SuccessRes{} }

// deleteProfileDocs documents account deletion.
//
//	@Summary	Delete the learner account
//	@Tags		Profile
//	@Produce	json
//	@Success	200	{object}	response.SuccessRes
//	@Router		/api/v1/me [delete]
func deleteProfileDocs() { _ = response.SuccessRes{} }

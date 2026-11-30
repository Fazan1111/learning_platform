package handler

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"mime"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"aipath/backend/internal/auth/dto"
	"aipath/backend/internal/auth/firebase"
	"aipath/backend/internal/auth/service"
	"aipath/backend/pkg/response"
	"aipath/backend/shared/actor"
)

const (
	authTimeout       = 6 * time.Second
	mailResponseFloor = 350 * time.Millisecond
)

// AuthHandler handles authentication and profile HTTP requests.
type AuthHandler struct {
	service       service.AuthService
	rateLimiter   *redis.Client
	origin        string
	secureCookies bool
	firebase      *firebase.Provider
}

// RequireUser authenticates a verified AIPath session and exposes only its canonical user ID downstream.
func (h *AuthHandler) RequireUser() gin.HandlerFunc {
	return func(c *gin.Context) {
		ctx, cancel := authContext(c)
		defer cancel()
		profile, err := h.service.Profile(ctx, h.accessCookie(c))
		if err != nil {
			writeError(c, err)
			return
		}
		actor.SetUserID(c, profile.ID)
		c.Next()
	}
}

// RequireCSRF exposes the browser CSRF check for protected feature modules.
func (h *AuthHandler) RequireCSRF() gin.HandlerFunc {
	return h.requireCSRF
}

// NewAuthHandler constructs the authentication HTTP handler.
func NewAuthHandler(
	authService service.AuthService,
	rateLimiter *redis.Client,
	origin string,
	secureCookies bool,
	firebaseProvider *firebase.Provider,
) *AuthHandler {
	return &AuthHandler{
		service: authService, rateLimiter: rateLimiter, origin: origin,
		secureCookies: secureCookies, firebase: firebaseProvider,
	}
}

// FirebaseGoogle signs in, links, or reauthenticates a Firebase Google identity.
func (h *AuthHandler) FirebaseGoogle(c *gin.Context) {
	var input dto.FirebaseRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	if h.firebase == nil || !h.allow(c, ctx, "firebase", "", 0) {
		if h.firebase == nil {
			writeError(c, service.ErrAuthentication)
		}
		return
	}
	identity, err := h.firebase.Verify(ctx, input.IDToken)
	if err != nil {
		writeError(c, service.ErrAuthentication)
		return
	}
	if input.Intent == "signin" {
		session, err := h.service.SignInFirebaseGoogle(
			ctx, identity.Subject, identity.Email, identity.Name, input.Locale,
		)
		h.writeSession(c, session, err)
		return
	}
	if input.Intent != service.FirebaseIntentLink && input.Intent != service.FirebaseIntentReauth ||
		!freshFirebaseAuthentication(identity.AuthenticatedAt, time.Now().UTC()) {
		writeError(c, service.ErrAuthentication)
		return
	}
	sessionID, err := h.service.ActorSessionID(
		ctx, h.accessCookie(c), input.Intent == service.FirebaseIntentLink,
	)
	if err == nil {
		err = h.service.CompleteFirebaseGoogleAction(
			ctx, sessionID, input.Intent, identity.Subject, identity.Email,
		)
	}
	writeNoContent(c, err)
}

func freshFirebaseAuthentication(authenticatedAt, now time.Time) bool {
	return !authenticatedAt.Before(now.Add(-5*time.Minute)) && !authenticatedAt.After(now.Add(30*time.Second))
}

// Register creates an email and password account.
func (h *AuthHandler) Register(c *gin.Context) {
	var input dto.RegisterRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	if !h.allow(c, ctx, "register", input.Email, 10) {
		return
	}
	started := time.Now()
	err := h.service.Register(ctx, input.Email, input.Password, input.DisplayName, input.Locale)
	waitMailResponse(ctx, started)
	writeNoContent(c, err)
}

// VerifyEmail consumes an email verification token.
func (h *AuthHandler) VerifyEmail(c *gin.Context) {
	var input dto.PasswordTokenRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	if !h.allow(c, ctx, "verify", input.Token, 5) {
		return
	}
	writeNoContent(c, h.service.VerifyEmail(ctx, input.Token, input.Password))
}

func (h *AuthHandler) sendEmail(kind string, send func(context.Context, string) error) gin.HandlerFunc {
	return func(c *gin.Context) {
		var input dto.EmailRequest
		if !readJSON(c, &input) {
			return
		}
		ctx, cancel := authContext(c)
		defer cancel()
		if !h.allow(c, ctx, kind, input.Email, 5) {
			return
		}
		started := time.Now()
		err := send(ctx, input.Email)
		waitMailResponse(ctx, started)
		writeNoContent(c, err)
	}
}

// ResendVerification sends another verification email.
func (h *AuthHandler) ResendVerification(c *gin.Context) {
	h.sendEmail("resend", h.service.ResendVerification)(c)
}

// ForgotPassword starts password recovery without revealing account existence.
func (h *AuthHandler) ForgotPassword(c *gin.Context) {
	h.sendEmail("forgot", h.service.ForgotPassword)(c)
}

// ResetPassword consumes a password recovery token.
func (h *AuthHandler) ResetPassword(c *gin.Context) {
	var input dto.PasswordTokenRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	if !h.allow(c, ctx, "reset", input.Token, 5) {
		return
	}
	writeNoContent(c, h.service.ResetPassword(ctx, input.Token, input.Password))
}

// Login creates a browser session.
func (h *AuthHandler) Login(c *gin.Context) {
	var input dto.LoginRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	if !h.allow(c, ctx, "login", input.Email, 10) {
		return
	}
	session, err := h.service.Login(ctx, input.Email, input.Password)
	h.writeSession(c, session, err)
}

// Refresh rotates a browser session.
func (h *AuthHandler) Refresh(c *gin.Context) {
	ctx, cancel := authContext(c)
	defer cancel()
	if !h.allow(c, ctx, "refresh", "", 0) {
		return
	}
	token := h.readCookie(c, h.refreshCookieName())
	session, err := h.service.Refresh(ctx, token)
	if errors.Is(err, service.ErrAuthentication) {
		h.clearSessionCookies(c)
	}
	h.writeSession(c, session, err)
}

// Logout revokes the current browser session.
func (h *AuthHandler) Logout(c *gin.Context) {
	ctx, cancel := authContext(c)
	defer cancel()
	if !h.allow(c, ctx, "logout", "", 0) {
		return
	}
	err := h.service.Logout(ctx, h.accessCookie(c))
	if err == nil {
		h.clearSessionCookies(c)
	}
	writeNoContent(c, err)
}

// Reauthenticate marks the current session as recently authenticated.
func (h *AuthHandler) Reauthenticate(c *gin.Context) {
	var input dto.ReauthenticateRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	sessionID, err := h.service.ActorSessionID(ctx, h.accessCookie(c), false)
	if err != nil {
		writeError(c, err)
		return
	}
	if !h.allow(c, ctx, "reauth", sessionID, 5) {
		return
	}
	writeNoContent(c, h.service.Reauthenticate(ctx, h.accessCookie(c), input.Password))
}

// Profile returns the current user profile.
func (h *AuthHandler) Profile(c *gin.Context) {
	ctx, cancel := authContext(c)
	defer cancel()
	user, err := h.service.Profile(ctx, h.accessCookie(c))
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, http.StatusOK, user)
}

// UpdateProfile changes the current user profile.
func (h *AuthHandler) UpdateProfile(c *gin.Context) {
	var input dto.ProfileUpdateRequest
	if !readJSON(c, &input) {
		return
	}
	ctx, cancel := authContext(c)
	defer cancel()
	user, err := h.service.UpdateProfile(ctx, h.accessCookie(c), input.DisplayName, input.Locale)
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, http.StatusOK, user)
}

// DeleteAccount removes the current account after service-level authorization.
func (h *AuthHandler) DeleteAccount(c *gin.Context) {
	ctx, cancel := authContext(c)
	defer cancel()
	err := h.service.DeleteAccount(ctx, h.accessCookie(c))
	if err == nil {
		h.clearSessionCookies(c)
	}
	writeNoContent(c, err)
}

func (h *AuthHandler) writeSession(c *gin.Context, session service.Session, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	h.SetSessionCookies(c, session)
	response.Success(c, http.StatusOK, session.Profile)
}

func readJSON(c *gin.Context, target any) bool {
	mediaType, _, err := mime.ParseMediaType(c.GetHeader("Content-Type"))
	if err != nil || mediaType != "application/json" {
		writeError(c, service.ErrInvalidInput)
		return false
	}

	body := http.MaxBytesReader(c.Writer, c.Request.Body, 12*1024)
	decoder := json.NewDecoder(body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(target); err != nil {
		writeError(c, service.ErrInvalidInput)
		return false
	}
	if err := decoder.Decode(new(json.RawMessage)); !errors.Is(err, io.EOF) {
		writeError(c, service.ErrInvalidInput)
		return false
	}
	return true
}

func waitMailResponse(ctx context.Context, started time.Time) {
	// A floor masks typical database timing differences between existing and absent accounts.
	timer := time.NewTimer(time.Until(started.Add(mailResponseFloor)))
	defer timer.Stop()
	select {
	case <-timer.C:
	case <-ctx.Done():
	}
}

func authContext(c *gin.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(c.Request.Context(), authTimeout)
}

func writeNoContent(c *gin.Context, err error) {
	if err != nil {
		writeError(c, err)
		return
	}
	response.Success(c, http.StatusOK, nil)
}

func writeError(c *gin.Context, err error) {
	switch {
	case errors.Is(err, service.ErrInvalidInput):
		response.Error(c, http.StatusBadRequest, "INVALID_AUTH_REQUEST", "Invalid authentication request")
	case errors.Is(err, service.ErrInvalidToken):
		response.Error(c, http.StatusBadRequest, "INVALID_AUTH_TOKEN", "Invalid or expired authentication token")
	case errors.Is(err, service.ErrAuthentication):
		response.Error(c, http.StatusUnauthorized, "AUTHENTICATION_REQUIRED", "Authentication failed")
	case errors.Is(err, service.ErrUnverified):
		response.Error(c, http.StatusForbidden, "EMAIL_VERIFICATION_REQUIRED", "Verify your email to sign in")
	case errors.Is(err, service.ErrReauthRequired):
		response.Error(c, http.StatusForbidden, "REAUTH_REQUIRED", "Recent authentication is required")
	case errors.Is(err, service.ErrAccountCollision):
		response.Error(c, http.StatusConflict, "ACCOUNT_LINK_REQUIRED", "Sign in to the existing account to link Google")
	case errors.Is(err, context.Canceled), errors.Is(err, context.DeadlineExceeded):
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Authentication is unavailable")
	default:
		response.Error(c, http.StatusInternalServerError, "INTERNAL_ERROR", "Internal server error")
	}
}

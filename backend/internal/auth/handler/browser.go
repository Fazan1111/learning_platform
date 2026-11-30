package handler

import (
	"context"
	"crypto/rand"
	"crypto/subtle"
	"encoding/base64"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/redis/go-redis/v9"

	"aipath/backend/internal/auth/service"
	"aipath/backend/pkg/response"
)

const refreshPath = "/api/v1/auth/refresh"

// CSRFResponse is the browser proof inside the shared success envelope.
type CSRFResponse struct {
	CSRFToken string `json:"csrfToken"`
}

var incrementRate = redis.NewScript(`
	local count = redis.call("INCR", KEYS[1])
	if count == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end
	return count
`)

// CSRF returns a browser CSRF proof.
func (h *AuthHandler) CSRF(c *gin.Context) {
	site := c.GetHeader("Sec-Fetch-Site")
	origin := c.GetHeader("Origin")
	if !h.fetchSiteAllowed(site, origin) || (origin != "" && !h.originAllowed(origin)) {
		csrfError(c)
		return
	}

	nonce := h.readCookie(c, h.csrfCookieName())
	if !validNonce(nonce) {
		var raw [32]byte
		rand.Read(raw[:])
		nonce = base64.RawURLEncoding.EncodeToString(raw[:])
		h.cookie(c, h.csrfCookieName(), nonce, "/", time.Time{}, 0)
	}
	response.Success(c, http.StatusOK, gin.H{"csrfToken": h.service.BrowserProof("csrf", nonce)})
}

func (h *AuthHandler) requireCSRF(c *gin.Context) {
	origins := c.Request.Header.Values("Origin")
	proofs := c.Request.Header.Values("X-CSRF-Token")
	nonce := h.readCookie(c, h.csrfCookieName())
	if len(origins) != 1 || !h.originAllowed(origins[0]) || len(proofs) != 1 || !validNonce(nonce) {
		csrfError(c)
		return
	}
	expected := h.service.BrowserProof("csrf", nonce)
	if subtle.ConstantTimeCompare([]byte(expected), []byte(proofs[0])) != 1 {
		csrfError(c)
		return
	}
	c.Next()
}

func (h *AuthHandler) fetchSiteAllowed(site, origin string) bool {
	switch site {
	case "", "same-origin", "none":
		return true
	case "same-site":
		return loopbackOriginsMatch(h.origin, origin)
	default:
		return false
	}
}

func (h *AuthHandler) originAllowed(origin string) bool {
	return origin == h.origin || loopbackOriginsMatch(h.origin, origin)
}

// loopbackOriginsMatch permits local development to switch between localhost,
// 127.0.0.1, and ::1 without weakening origin checks for non-loopback hosts.
func loopbackOriginsMatch(configured, requested string) bool {
	want, err := url.Parse(configured)
	if err != nil || !isLoopbackHost(want.Hostname()) {
		return false
	}
	got, err := url.Parse(requested)
	if err != nil || got.User != nil || got.RawQuery != "" || got.Fragment != "" ||
		got.Path != "" || !isLoopbackHost(got.Hostname()) {
		return false
	}
	return got.Scheme == want.Scheme && got.Port() == want.Port()
}

func isLoopbackHost(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func (h *AuthHandler) SetSessionCookies(c *gin.Context, session service.Session) {
	// JWT authorization still expires at AccessExpiresAt. Keep the signed session reference for logout.
	h.cookie(c, h.accessCookieName(), session.AccessToken, "/", session.RefreshExpiresAt, 0)
	h.cookie(c, h.refreshCookieName(), session.RefreshToken, refreshPath, session.RefreshExpiresAt, 0)
}

func (h *AuthHandler) clearSessionCookies(c *gin.Context) {
	expired := time.Unix(1, 0)
	h.cookie(c, h.accessCookieName(), "", "/", expired, -1)
	h.cookie(c, h.refreshCookieName(), "", refreshPath, expired, -1)
}

func (h *AuthHandler) cookie(c *gin.Context, name, value, path string, expiry time.Time, maxAge int) {
	http.SetCookie(c.Writer, &http.Cookie{
		Name: name, Value: value, Path: path, Expires: expiry, MaxAge: maxAge,
		HttpOnly: true, Secure: h.secureCookies, SameSite: http.SameSiteLaxMode,
	})
}

func (h *AuthHandler) accessCookieName() string {
	if h.secureCookies {
		return "__Host-aipath_access"
	}
	return "aipath_access"
}

func (h *AuthHandler) refreshCookieName() string {
	if h.secureCookies {
		return "__Secure-aipath_refresh"
	}
	return "aipath_refresh"
}

func (h *AuthHandler) csrfCookieName() string {
	if h.secureCookies {
		return "__Host-aipath_csrf"
	}
	return "aipath_csrf"
}

func (h *AuthHandler) accessCookie(c *gin.Context) string {
	return h.readCookie(c, h.accessCookieName())
}

func (h *AuthHandler) readCookie(c *gin.Context, name string) string {
	cookies := c.Request.CookiesNamed(name)
	if len(cookies) != 1 {
		return ""
	}
	return cookies[0].Value
}

func (h *AuthHandler) allow(c *gin.Context, ctx context.Context, action, target string, perTarget int64) bool {
	ctx, cancel := context.WithTimeout(ctx, 750*time.Millisecond)
	defer cancel()
	if !h.checkLimit(c, ctx, action+":ip", c.ClientIP(), 120, time.Minute) {
		return false
	}
	if perTarget == 0 || target == "" {
		return true
	}
	normalized := strings.ToLower(strings.TrimSpace(target))
	return h.checkLimit(c, ctx, action+":target", normalized, perTarget, 15*time.Minute)
}

func (h *AuthHandler) checkLimit(
	c *gin.Context, ctx context.Context, scope, value string, maximum int64, window time.Duration,
) bool {
	if h.rateLimiter == nil {
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Authentication is unavailable")
		return false
	}
	key := "aipath:v1:auth:rl:" + h.service.BrowserProof("limit", scope+":"+value)
	seconds := int64(window / time.Second)
	count, err := incrementRate.Run(ctx, h.rateLimiter, []string{key}, seconds).Int64()
	if err != nil {
		response.Error(c, http.StatusServiceUnavailable, "DEPENDENCY_UNAVAILABLE", "Authentication is unavailable")
		return false
	}
	if count > maximum {
		c.Header("Retry-After", strconv.FormatInt(seconds, 10))
		response.Error(c, http.StatusTooManyRequests, "AUTH_RATE_LIMITED", "Try again later")
		return false
	}
	return true
}

func validNonce(raw string) bool {
	if len(raw) != base64.RawURLEncoding.EncodedLen(32) {
		return false
	}
	nonce, err := base64.RawURLEncoding.DecodeString(raw)
	return err == nil && len(nonce) == 32 && base64.RawURLEncoding.EncodeToString(nonce) == raw
}

func csrfError(c *gin.Context) {
	response.Error(c, http.StatusForbidden, "CSRF_INVALID", "Invalid request origin or CSRF proof")
}

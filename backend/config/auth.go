package config

import (
	"encoding/base64"
	"errors"
	"net"
	"net/url"
	"os"
	"strconv"
	"strings"
)

// Auth contains the browser authentication settings.
type Auth struct {
	Enabled           bool
	SigningKey        []byte
	Origin            string
	SecureCookies     bool
	FirebaseProjectID string
}

// LoadAuth returns disabled settings when authentication has not been enabled.
func LoadAuth() (Auth, error) {
	enabled := os.Getenv("AUTH_ENABLED")
	if enabled == "" || enabled == "false" {
		return Auth{}, nil
	}
	if enabled != "true" {
		return Auth{}, errors.New("AUTH_ENABLED must be true or false")
	}

	key, err := base64.RawURLEncoding.DecodeString(os.Getenv("AUTH_SIGNING_KEY"))
	if err != nil || len(key) < 32 || len(key) > 64 {
		return Auth{}, errors.New("AUTH_SIGNING_KEY must be 32–64 random bytes encoded as unpadded base64url")
	}
	origin, err := url.Parse(os.Getenv("PUBLIC_BASE_URL"))
	if err != nil || origin.Hostname() == "" || origin.User != nil || origin.RawQuery != "" ||
		origin.Fragment != "" || origin.ForceQuery || origin.RawPath != "" ||
		(origin.Path != "" && origin.Path != "/") {
		return Auth{}, errors.New("PUBLIC_BASE_URL must be an HTTP(S) origin")
	}
	host := origin.Hostname()
	if strings.ToLower(host) != host || strings.HasSuffix(host, ".") {
		return Auth{}, errors.New("PUBLIC_BASE_URL must use a lowercase canonical host")
	}
	if port := origin.Port(); port != "" {
		value, err := strconv.Atoi(port)
		if err != nil || value < 1 || value > 65535 || strconv.Itoa(value) != port ||
			(origin.Scheme == "https" && value == 443) || (origin.Scheme == "http" && value == 80) {
			return Auth{}, errors.New("PUBLIC_BASE_URL must use a canonical port")
		}
	}
	secure := origin.Scheme == "https"
	if !secure {
		loopback := host == "localhost" || net.ParseIP(host).IsLoopback()
		if origin.Scheme != "http" || !loopback || os.Getenv("APP_ENV") == "production" {
			return Auth{}, errors.New("PUBLIC_BASE_URL requires HTTPS outside loopback development")
		}
	}

	return Auth{
		Enabled: true, SigningKey: key, Origin: origin.Scheme + "://" + origin.Host, SecureCookies: secure,
		FirebaseProjectID: strings.TrimSpace(os.Getenv("FIREBASE_PROJECT_ID")),
	}, nil
}

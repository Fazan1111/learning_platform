package routers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRequestLogUsesRouteTemplateAndOmitsQuery(t *testing.T) {
	var output bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&output, nil)))
	defer slog.SetDefault(previous)

	ok := func(context.Context) error { return nil }
	router, err := NewRouter(false, ok, ok, ModuleDependencies{})
	if err != nil {
		t.Fatal(err)
	}
	router.GET("/resources/:id", func(c *gin.Context) { c.Status(http.StatusNoContent) })
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/resources/private-id?token=sensitive", nil)
	router.ServeHTTP(response, request)

	logged := output.String()
	for _, expected := range []string{
		`"msg":"http request completed"`, `"method":"GET"`, `"route":"/resources/:id"`, `"status":204`,
	} {
		if !strings.Contains(logged, expected) {
			t.Fatalf("request log %q does not contain %q", logged, expected)
		}
	}
	if strings.Contains(logged, "private-id") || strings.Contains(logged, "sensitive") {
		t.Fatalf("request log contains URL parameters: %s", logged)
	}
}

func TestHealth(t *testing.T) {
	ok := func(context.Context) error { return nil }
	fail := func(context.Context) error { return errors.New("sensitive dependency details") }
	panicCheck := func(context.Context) error { panic("sensitive dependency details") }
	tests := []struct {
		name         string
		path         string
		databasePing func(context.Context) error
		redisPing    func(context.Context) error
		status       int
		payloadKey   string
		payloadValue string
	}{
		{"live when dependencies fail", "/health/live", fail, fail, 200, "status", "ok"},
		{"ready", "/health/ready", ok, ok, 200, "status", "ready"},
		{"database failure", "/health/ready", fail, ok, 503, "code", "DEPENDENCY_UNAVAILABLE"},
		{"redis failure", "/health/ready", ok, fail, 503, "code", "DEPENDENCY_UNAVAILABLE"},
		{"panic", "/health/ready", panicCheck, ok, 500, "code", "INTERNAL_ERROR"},
	}
	gin.SetMode(gin.TestMode)

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			router, err := NewRouter(true, tc.databasePing, tc.redisPing, ModuleDependencies{})
			if err != nil {
				t.Fatal(err)
			}

			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if response.Code != tc.status {
				t.Fatalf("status = %d, want %d", response.Code, tc.status)
			}

			var payload map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			value := payload[tc.payloadKey]
			if tc.status < http.StatusBadRequest {
				data, ok := payload["data"].(map[string]any)
				if !ok {
					t.Fatalf("success data = %#v", payload["data"])
				}
				value = data[tc.payloadKey]
			}
			if got := value; got != tc.payloadValue {
				t.Fatalf("%s = %q, want %q", tc.payloadKey, got, tc.payloadValue)
			}
			requestID := response.Header().Get("X-Request-ID")
			if requestID == "" || tc.status >= 500 && payload["requestId"] != requestID {
				t.Fatal("request ID is missing or differs between header and error payload")
			}
			if strings.Contains(response.Body.String(), "sensitive") {
				t.Fatal("response contains dependency details")
			}
			if response.Header().Get("Cache-Control") != "no-store" ||
				response.Header().Get("Strict-Transport-Security") == "" {
				t.Fatal("missing security or cache headers")
			}
		})
	}
}

func TestReadinessPropagatesRequestContext(t *testing.T) {
	type contextKey struct{}
	requestCtx, cancel := context.WithCancel(context.WithValue(context.Background(), contextKey{}, "readiness"))
	cancel()

	var checks int
	check := func(ctx context.Context) error {
		checks++
		if ctx.Value(contextKey{}) != "readiness" || !errors.Is(ctx.Err(), context.Canceled) {
			t.Error("dependency did not receive the canceled request context and its values")
		}
		if _, ok := ctx.Deadline(); !ok {
			t.Error("dependency check has no deadline")
		}
		return nil
	}

	router, err := NewRouter(false, check, check, ModuleDependencies{})
	if err != nil {
		t.Fatal(err)
	}
	response := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/health/ready", nil).WithContext(requestCtx)
	router.ServeHTTP(response, request)
	if checks != 2 || response.Code != http.StatusOK {
		t.Fatalf("got %d checks and status %d, want two checks and 200", checks, response.Code)
	}
}

func TestPublicCatalogRejectsInvalidInputBeforeReading(t *testing.T) {
	ok := func(context.Context) error { return nil }
	router, err := NewRouter(false, ok, ok, ModuleDependencies{})
	if err != nil {
		t.Fatal(err)
	}

	for _, path := range []string{
		"/api/v1/domains?locale=fr",
		"/api/v1/domains?limit=101",
		"/api/v1/domains?page=0",
		"/api/v1/domains?locale=ar&locale=en",
		"/api/v1/domains?domainId=unsupported-filter",
		"/api/v1/courses?domainId=not-a-uuid",
		"/api/v1/courses?level=expert",
		"/api/v1/lessons/slug-is-not-supported",
		"/api/v1/examples?type=unsupported",
	} {
		t.Run(path, func(t *testing.T) {
			response := httptest.NewRecorder()
			router.ServeHTTP(response, httptest.NewRequest(http.MethodGet, path, nil))
			if response.Code != http.StatusBadRequest {
				t.Fatalf("status = %d, body = %s", response.Code, response.Body)
			}

			var payload map[string]any
			if err := json.Unmarshal(response.Body.Bytes(), &payload); err != nil {
				t.Fatal(err)
			}
			if got := payload["code"]; got != "INVALID_CATALOG_QUERY" {
				t.Fatalf("code = %q", got)
			}
		})
	}
}

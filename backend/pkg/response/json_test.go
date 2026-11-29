package response

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestSuccess(t *testing.T) {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(response)

	Success(context, http.StatusOK, gin.H{"id": "course-id"})

	var body struct {
		Message    string         `json:"message"`
		Data       map[string]any `json:"data"`
		StatusCode int            `json:"status_code"`
	}
	if err := json.Unmarshal(response.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if response.Code != http.StatusOK || body.Message != "SUCCESS" || body.StatusCode != http.StatusOK ||
		body.Data["id"] != "course-id" {
		t.Fatalf("unexpected success response: status %d, body %+v", response.Code, body)
	}
}

func TestError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Header("X-Request-ID", "request-id")

	Error(context, http.StatusNotFound, "CATALOG_NOT_FOUND", "Catalog item not found")

	var body ErrorRes
	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if recorder.Code != http.StatusNotFound || body.StatusCode != http.StatusNotFound ||
		body.Code != "CATALOG_NOT_FOUND" || body.RequestID != "request-id" {
		t.Fatalf("unexpected error response: status %d, body %+v", recorder.Code, body)
	}
}

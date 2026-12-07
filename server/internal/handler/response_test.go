package handler

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/TaxBandits/tbs-go-sdk-v2.0.x/server/pkg/dtos"
	"github.com/gin-gonic/gin"
)

func writeError(err error) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	rec := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(rec)
	WriteInternalError(c, err)
	return rec
}

func TestWriteInternalErrorMapsValidationErrorsTo400(t *testing.T) {
	rec := writeError(fmt.Errorf("create: %w", &dtos.ValidationError{Message: "ReturnData exceeds 250 records"}))

	if rec.Code != http.StatusBadRequest {
		t.Errorf("status = %d, want 400", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "ReturnData exceeds 250 records") {
		t.Errorf("body = %s, want the validation message", rec.Body)
	}
}

func TestWriteInternalErrorKeepsUpstreamPayloadForAuthErrors(t *testing.T) {
	rec := writeError(&dtos.AuthError{HTTPStatus: http.StatusUnauthorized, Payload: map[string]any{"StatusMessage": "Invalid credentials"}})

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if !strings.Contains(rec.Body.String(), "Invalid credentials") {
		t.Errorf("body = %s, want the OAuth payload", rec.Body)
	}
}

func TestWriteInternalErrorFallsBackToTheMessage(t *testing.T) {
	rec := writeError(errors.New("boom"))

	if rec.Code != http.StatusInternalServerError || !strings.Contains(rec.Body.String(), "boom") {
		t.Errorf("status = %d, body = %s, want 500 with the message", rec.Code, rec.Body)
	}
}

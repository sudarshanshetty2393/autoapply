package health

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type fakeHealthRepository struct {
	err httperror.AppError
}

func (f fakeHealthRepository) Ping(context.Context, *gorm.DB) httperror.AppError {
	return f.err
}

func TestGetHealthUp(t *testing.T) {
	gin.SetMode(gin.TestMode)

	ctrl := NewHealthController(NewHealthService(fakeHealthRepository{}, "AUTOAPPLY"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", http.NoBody)

	if err := ctrl.GetHealth(c); err != nil {
		t.Fatalf("GetHealth returned error: %+v", err)
	}

	var resp HealthResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decode body: %v", err)
	}

	want := HealthResponse{Status: StatusOK, Service: "AUTOAPPLY", Database: StatusUp}
	if w.Code != http.StatusOK || resp != want {
		t.Errorf("got %d %+v, want 200 %+v", w.Code, resp, want)
	}
}

func TestGetHealthDatabaseDown(t *testing.T) {
	gin.SetMode(gin.TestMode)

	repoErr := httperror.NewHTTPError(httperror.SERVICE_UNAVAILABLE, "database is unreachable")
	ctrl := NewHealthController(NewHealthService(fakeHealthRepository{err: repoErr}, "AUTOAPPLY"))

	w := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(w)
	c.Request = httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/health", http.NoBody)

	err := ctrl.GetHealth(c)
	if err == nil || err.Code != httperror.SERVICE_UNAVAILABLE {
		t.Fatalf("GetHealth error = %+v, want 503", err)
	}
}

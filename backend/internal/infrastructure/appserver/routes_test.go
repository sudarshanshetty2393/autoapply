package appserver

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

type errorBody struct {
	Code      int    `json:"code"`
	Message   string `json:"message"`
	ErrorCode string `json:"errorCode"`
}

func TestWrapHandler(t *testing.T) {
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/ok", wrapHandler(func(c *gin.Context) httperror.AppError {
		c.JSON(http.StatusOK, gin.H{"status": "OK"})
		return nil
	}))
	r.GET("/not-found", wrapHandler(func(*gin.Context) httperror.AppError {
		return httperror.NewHTTPError(httperror.NOT_FOUND, "resume not found")
	}))

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/ok", http.NoBody))

	if w.Code != http.StatusOK || w.Body.String() != `{"status":"OK"}` {
		t.Errorf("/ok = %d %s, want 200 {\"status\":\"OK\"}", w.Code, w.Body.String())
	}

	w = httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/not-found", http.NoBody))

	var got errorBody
	if err := json.Unmarshal(w.Body.Bytes(), &got); err != nil {
		t.Fatalf("decode body %q: %v", w.Body.String(), err)
	}

	want := errorBody{Code: httperror.NOT_FOUND, Message: "resume not found", ErrorCode: "NOT_FOUND"}
	if w.Code != httperror.NOT_FOUND || got != want {
		t.Errorf("/not-found = %d %+v, want 404 %+v", w.Code, got, want)
	}
}

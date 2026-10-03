package resume

import (
	"bytes"
	"encoding/json"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/testutil"
)

func router(e *env) *gin.Engine {
	gin.SetMode(gin.TestMode)

	ctrl := NewResumeController(e.svc, e.svc.settings.MaxFileSizeBytes)
	wrap := func(f func(*gin.Context) httperror.AppError) gin.HandlerFunc {
		return func(c *gin.Context) {
			if err := f(c); err != nil {
				c.AbortWithStatusJSON(err.Code, gin.H{"message": err.Message})
			}
		}
	}

	r := gin.New()
	r.Use(func(c *gin.Context) {
		c.Request = c.Request.WithContext(common.SetAuthInCtx(c.Request.Context(), e.user.ID, roleenum.USER, "session"))
	})
	r.POST("/resumes", wrap(ctrl.UploadResume))
	r.GET("/resumes/:id/view", wrap(ctrl.ViewResume))

	return r
}

func multipartBody(t *testing.T, fields map[string]string, fileName string, data []byte) (*bytes.Buffer, string) {
	t.Helper()

	var body bytes.Buffer
	w := multipart.NewWriter(&body)

	for k, v := range fields {
		_ = w.WriteField(k, v)
	}

	if data != nil {
		part, _ := w.CreateFormFile("file", fileName)
		_, _ = part.Write(data)
	}

	_ = w.Close()

	return &body, w.FormDataContentType()
}

func TestUploadAndViewOverHTTP(t *testing.T) {
	e := newEnv(t)
	r := router(e)

	body, ctype := multipartBody(t, map[string]string{"name": "Backend", "roleTags": "Backend,SDE-1"}, "cv.pdf", testutil.MakePDF("hello"))
	req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/resumes", body)
	req.Header.Set("Content-Type", ctype)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	if w.Code != http.StatusOK {
		t.Fatalf("upload = %d %s", w.Code, w.Body.String())
	}

	var created ResumeResponse
	_ = json.Unmarshal(w.Body.Bytes(), &created)

	if created.ViewURL == "" || len(created.RoleTags) != 2 {
		t.Errorf("created = %+v", created)
	}

	view := httptest.NewRecorder()
	r.ServeHTTP(view, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/resumes/"+created.Id+"/view", http.NoBody))

	if view.Code != http.StatusOK || view.Header().Get("Content-Type") != ContentTypePDF ||
		view.Header().Get("Content-Disposition") != `inline; filename=cv.pdf` ||
		view.Header().Get("Cache-Control") != "private, no-store" || !bytes.HasPrefix(view.Body.Bytes(), []byte("%PDF-")) {
		t.Errorf("view = %d %v", view.Code, view.Header())
	}

	missing, ctype2 := multipartBody(t, map[string]string{"name": "x"}, "", nil)
	req2 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/resumes", missing)
	req2.Header.Set("Content-Type", ctype2)
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)

	if w2.Code != http.StatusBadRequest {
		t.Errorf("missing file = %d", w2.Code)
	}

	huge, ctype3 := multipartBody(t, map[string]string{"name": "x"}, "big.pdf", append([]byte("%PDF-"), make([]byte, 3<<20)...))
	req3 := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/resumes", huge)
	req3.Header.Set("Content-Type", ctype3)
	w3 := httptest.NewRecorder()
	r.ServeHTTP(w3, req3)

	if w3.Code != http.StatusRequestEntityTooLarge {
		t.Errorf("huge file = %d %s", w3.Code, w3.Body.String())
	}
}

package site

import (
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

const (
	cacheHeader = "public, max-age=600"
	htmlType    = "text/html; charset=utf-8"
	xmlType     = "application/xml; charset=utf-8"
)

// SiteController serves pages, not JSON, so its routes are outside /api and not in the API description.
type SiteController struct {
	siteService SiteService
}

func NewSiteController(s SiteService) *SiteController {
	return &SiteController{siteService: s}
}

func (sc *SiteController) Page(c *gin.Context) httperror.AppError {
	html, found, err := sc.siteService.Page(c.Request.Context(), strings.ToLower(c.Param("slug")))
	if err != nil {
		return err
	}
	status := http.StatusOK
	if !found {
		status = http.StatusNotFound
	}
	c.Header("Cache-Control", cacheHeader)
	c.Data(status, htmlType, html)

	return nil
}

func (sc *SiteController) Sitemap(c *gin.Context) httperror.AppError {
	out, err := sc.siteService.Sitemap(c.Request.Context())
	if err != nil {
		return err
	}
	c.Header("Cache-Control", cacheHeader)
	c.Data(http.StatusOK, xmlType, out)

	return nil
}

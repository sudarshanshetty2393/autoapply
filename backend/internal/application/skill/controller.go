package skill

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/skills"
)

const (
	defaultLimit = 20
	maxLimit     = 100
)

type SkillResponse struct {
	Name     string `json:"name"`
	Category string `json:"category"`
}

type SkillController struct{}

func NewSkillController() *SkillController {
	return &SkillController{}
}

// @Summary Search the skills dictionary
// @Description Case-insensitive search by name or alias, for autocomplete.
// @Tags Skills
// @Produce json
// @Param q query string false "Search text"
// @Param limit query int false "Max results (default 20, max 100)"
// @Success 200 {array} SkillResponse "Skills"
// @Router /api/v1/skills [get]
func (sc *SkillController) SearchSkills(c *gin.Context) httperror.AppError {
	limit := defaultLimit
	if raw := c.Query("limit"); raw != "" {
		parsed, err := strconv.Atoi(raw)
		if err != nil || parsed < 1 || parsed > maxLimit {
			return httperror.NewHTTPError(httperror.BAD_REQUEST, "limit must be between 1 and 100")
		}
		limit = parsed
	}

	found := skills.Default().Search(c.Query("q"), limit)

	resp := make([]SkillResponse, 0, len(found))
	for _, s := range found {
		resp = append(resp, SkillResponse{Name: s.Name, Category: s.Category})
	}

	c.JSON(http.StatusOK, resp)

	return nil
}

package admin

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type AdminController struct {
	adminService AdminService
}

func NewAdminController(adminService AdminService) *AdminController {
	return &AdminController{
		adminService: adminService,
	}
}

// @Summary Invite a user
// @Description Creates a PENDING invite, or re-activates a revoked one. Admin only.
// @Tags Admin
// @Accept json
// @Produce json
// @Param request body CreateInviteRequest true "Email and role"
// @Success 200 {object} InviteResponse "Invite created"
// @Failure 400 {object} map[string]interface{} "Invalid email or role"
// @Failure 403 {object} map[string]interface{} "Admin access required"
// @Failure 409 {object} map[string]interface{} "Email is already invited"
// @Router /api/v1/admin/invites [post]
func (ac *AdminController) CreateInvite(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	adminId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req CreateInviteRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := ac.adminService.CreateInvite(ctx, adminId, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary List invites
// @Description Lists invites, newest first, optionally filtered by status. Admin only.
// @Tags Admin
// @Produce json
// @Param status query string false "PENDING, ACCEPTED or REVOKED"
// @Success 200 {array} InviteResponse "Invites"
// @Failure 403 {object} map[string]interface{} "Admin access required"
// @Router /api/v1/admin/invites [get]
func (ac *AdminController) ListInvites(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	var req ListInvitesRequest
	if bindErr := c.ShouldBindQuery(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := ac.adminService.ListInvites(ctx, req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Revoke an invite
// @Description Revokes the invite; an existing account is disabled and logged out everywhere. Data is kept. Admin only.
// @Tags Admin
// @Produce json
// @Param id path string true "Invite id"
// @Success 200 {object} InviteResponse "Invite revoked"
// @Failure 403 {object} map[string]interface{} "Admin access required"
// @Failure 404 {object} map[string]interface{} "Invite not found"
// @Failure 409 {object} map[string]interface{} "Own invite or last admin"
// @Router /api/v1/admin/invites/{id} [delete]
func (ac *AdminController) RevokeInvite(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	adminId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := ac.adminService.RevokeInvite(ctx, adminId, c.Param("id"))
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary List users
// @Description Lists all users with role, status and last login. Admin only.
// @Tags Admin
// @Produce json
// @Success 200 {array} UserResponse "Users"
// @Failure 403 {object} map[string]interface{} "Admin access required"
// @Router /api/v1/admin/users [get]
func (ac *AdminController) ListUsers(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	resp, err := ac.adminService.ListUsers(ctx)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Change a user's role
// @Description Promotes or demotes a user. The last active admin cannot be demoted. Admin only.
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "User id"
// @Param request body UpdateUserRoleRequest true "New role"
// @Success 200 {object} UserResponse "Updated user"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 409 {object} map[string]interface{} "Last admin"
// @Router /api/v1/admin/users/{id}/role [patch]
func (ac *AdminController) UpdateUserRole(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	adminId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req UpdateUserRoleRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := ac.adminService.UpdateUserRole(ctx, adminId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

// @Summary Disable or re-enable a user
// @Description DISABLED logs the user out everywhere; ACTIVE restores access. Admin only.
// @Tags Admin
// @Accept json
// @Produce json
// @Param id path string true "User id"
// @Param request body UpdateUserStatusRequest true "New status"
// @Success 200 {object} UserResponse "Updated user"
// @Failure 404 {object} map[string]interface{} "User not found"
// @Failure 409 {object} map[string]interface{} "Own account or last admin"
// @Router /api/v1/admin/users/{id}/status [patch]
func (ac *AdminController) UpdateUserStatus(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	adminId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	var req UpdateUserStatusRequest
	if bindErr := c.ShouldBindJSON(&req); bindErr != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(bindErr, &req))
	}

	resp, err := ac.adminService.UpdateUserStatus(ctx, adminId, c.Param("id"), req)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

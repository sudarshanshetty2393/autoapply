package auth

import (
	"net/http"
	"net/url"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/customvalidator"
)

type AuthController struct {
	authService AuthService
	settings    Settings
}

func NewAuthController(authService AuthService, settings Settings) *AuthController {
	return &AuthController{
		authService: authService,
		settings:    settings,
	}
}

// @Summary Start Google login
// @Description Redirects to Google's sign-in page. Open it in a browser. next is the app page to return to.
// @Tags Auth
// @Param next query string false "Path in the web app to open after login"
// @Success 302 "Redirect to Google"
// @Failure 503 {object} map[string]interface{} "Google login is not configured"
// @Router /api/v1/auth/login [get]
func (ac *AuthController) Login(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	resp, err := ac.authService.StartLogin(ctx, c.Query("next"))
	if err != nil {
		return err
	}

	ac.setCookie(c, OAuthCookieName, resp.OAuthCookie, OAuthCookiePath, int(OAuthStateTTL.Seconds()))
	c.Redirect(http.StatusFound, resp.RedirectURL)

	return nil
}

// @Summary Google login callback
// @Description Google redirects here after sign-in. Sets the aa_session cookie and redirects.
// @Tags Auth
// @Param state query string true "OAuth state"
// @Param code query string true "One-time authorization code"
// @Success 302 "Redirect to the web app (the requested page, or /login?error=<reason>)"
// @Failure 400 {object} map[string]interface{} "Invalid or expired login state"
// @Failure 401 {object} map[string]interface{} "Google login failed"
// @Failure 403 {object} map[string]interface{} "Email is not invited or account is disabled"
// @Router /api/v1/auth/callback [get]
func (ac *AuthController) Callback(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	oauthCookie, _ := c.Cookie(OAuthCookieName)
	ac.clearCookie(c, OAuthCookieName, OAuthCookiePath)

	resp, err := ac.authService.CompleteLogin(ctx, CallbackRequest{
		State:       c.Query("state"),
		Code:        c.Query("code"),
		Error:       c.Query("error"),
		OAuthCookie: oauthCookie,
		Client:      clientInfo(c),
	})
	if err != nil {
		// the browser is on the API's page here: send it back to the app's login page with a reason
		reason, ok := loginErrorReasons[err.Message]
		if !ok {
			reason = "failed"
		}
		c.Redirect(http.StatusFound, ac.webURL("/login?error="+url.QueryEscape(reason)))

		return nil
	}

	ac.setSessionCookie(c, resp)
	c.Redirect(http.StatusFound, ac.webURL(resp.Next))

	return nil
}

// @Summary Sign-in options
// @Description Which sign-in methods this server offers (Google, local dev login).
// @Tags Auth
// @Produce json
// @Success 200 {object} ConfigResponse "Options"
// @Router /api/v1/auth/config [get]
func (ac *AuthController) Config(c *gin.Context) httperror.AppError {
	c.JSON(http.StatusOK, ac.authService.Config())
	return nil
}

func (ac *AuthController) webURL(path string) string {
	if path == "" {
		path = "/"
	}

	return strings.TrimRight(ac.settings.WebBaseURL, "/") + path
}

// @Summary Local-only test login
// @Description Logs in an invited email without Google. Only exists when ENV=local and AUTH_DEVLOGIN=true.
// @Tags Auth
// @Accept json
// @Produce json
// @Param request body DevLoginRequest true "Email to log in as"
// @Success 200 {object} UserResponse "Logged in; aa_session cookie set"
// @Failure 403 {object} map[string]interface{} "Email is not invited or account is disabled"
// @Router /api/v1/auth/dev-login [post]
func (ac *AuthController) DevLogin(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	var req DevLoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		return httperror.NewHTTPError(httperror.BAD_REQUEST, customvalidator.ConvertValidationErrorsGeneric(err, &req))
	}

	resp, err := ac.authService.DevLogin(ctx, req, clientInfo(c))
	if err != nil {
		return err
	}

	ac.setSessionCookie(c, resp)
	c.JSON(http.StatusOK, resp.User)

	return nil
}

// @Summary Log out
// @Description Revokes the current session and clears the cookie. Other devices stay logged in.
// @Tags Auth
// @Produce json
// @Success 200 {object} MessageResponse "Logged out"
// @Failure 401 {object} map[string]interface{} "Login required"
// @Router /api/v1/auth/logout [post]
func (ac *AuthController) Logout(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	sessionId, err := common.ExtractSessionIdFromCtx(ctx)
	if err != nil {
		return err
	}

	if err := ac.authService.Logout(ctx, sessionId); err != nil {
		return err
	}

	ac.clearCookie(c, SessionCookieName, "/")
	c.JSON(http.StatusOK, MessageResponse{Message: "logged out"})

	return nil
}

// @Summary Current user
// @Description Returns the logged-in user, including role.
// @Tags Auth
// @Produce json
// @Success 200 {object} UserResponse "Logged-in user"
// @Failure 401 {object} map[string]interface{} "Login required"
// @Router /api/v1/auth/me [get]
func (ac *AuthController) GetMe(c *gin.Context) httperror.AppError {
	ctx := c.Request.Context()

	userId, err := common.ExtractUserIdFromCtx(ctx)
	if err != nil {
		return err
	}

	resp, err := ac.authService.GetMe(ctx, userId)
	if err != nil {
		return err
	}
	c.JSON(http.StatusOK, resp)

	return nil
}

func (ac *AuthController) setSessionCookie(c *gin.Context, resp LoginResult) {
	ac.setCookie(c, SessionCookieName, resp.SessionToken, "/", int(ac.settings.SessionTTL.Seconds()))
}

func (ac *AuthController) setCookie(c *gin.Context, name string, value string, path string, maxAge int) {
	// Secure comes from AUTH_COOKIESECURE: true on servers, false only for local http.
	http.SetCookie(c.Writer, &http.Cookie{ //nolint:gosec // Secure is configurable on purpose, see above
		Name:     name,
		Value:    value,
		Path:     path,
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   ac.settings.CookieSecure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (ac *AuthController) clearCookie(c *gin.Context, name string, path string) {
	ac.setCookie(c, name, "", path, -1)
}

func clientInfo(c *gin.Context) ClientInfo {
	return ClientInfo{
		UserAgent: c.Request.UserAgent(),
		IpAddress: c.ClientIP(),
	}
}

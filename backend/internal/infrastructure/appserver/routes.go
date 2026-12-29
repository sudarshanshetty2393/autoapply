package appserver

import (
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"

	"github.com/sudarshanshetty2393/autoapply/backend/internal"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/account"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/admin"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/answer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/apply"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/dashboard"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/discover"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/extension"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/health"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/job"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/notification"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/onboarding"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/payment"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/profile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/searchprofile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/site"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/skill"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/skillyear"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/tailor"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/writer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/roleenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/errorreport"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/httperror"
)

func LoadRoutes(r *gin.Engine, s internal.Services) {
	// Swagger documentation route
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	registerHealthCheckRoutes(r, s.HealthService)

	// plain HTML for people without an account and search engines (deploy/Caddyfile sends these paths here)
	public := site.NewSiteController(s.SiteService)
	r.GET(site.Path, wrapHandler(public.Page))
	r.GET(site.Path+"/:slug", wrapHandler(public.Page))
	r.GET("/sitemap.xml", wrapHandler(public.Sitemap))

	api := r.Group("/api")
	v1 := api.Group("/v1")

	authMiddleware := AuthMiddleware(s.AuthService)

	registerAuthRoutes(v1, s.AuthService, s.AuthSettings, authMiddleware)

	adminGroup := v1.Group("/admin", authMiddleware, RequireRole(roleenum.ADMIN))
	registerAdminRoutes(adminGroup, s.AdminService)
	registerAdminCompanyRoutes(adminGroup, s.CompanyService)
	registerAdminPlanRoutes(adminGroup, s.PlanService)
	payments := payment.NewPaymentController(s.PaymentService)
	adminGroup.GET("/payments", wrapHandler(payments.All))
	adminGroup.POST("/payments/:id/refund", wrapHandler(payments.Refund))
	adminGroup.GET("/coupons", wrapHandler(payments.Coupons))
	adminGroup.POST("/coupons", wrapHandler(payments.CreateCoupon))
	adminGroup.POST("/coupons/:id", wrapHandler(payments.UpdateCoupon))
	v1.POST("/payments/webhook", wrapHandler(payments.Webhook)) // signed by Cashfree instead of a login

	// everything below needs a logged-in user
	user := v1.Group("", authMiddleware, RateLimitByUser(s.RateLimit))
	registerProfileRoutes(user, s.ProfileService)
	registerAnswerRoutes(user, s.AnswerService)
	registerSkillYearRoutes(user, s.SkillYearService)
	registerSkillRoutes(user)
	registerResumeRoutes(user, s.ResumeService, s.ResumeSettings)
	registerSearchProfileRoutes(user, s.SearchService)
	registerControlRoutes(user, s.ControlService)
	registerCompanyRoutes(user, s.CompanyService)
	registerMatchingRoutes(user, s.MatchingService, s.ApplyService)
	registerTailorRoutes(user, s.TailorService, s.TailorSettings)
	registerWriterRoutes(user, s.WriterService, s.WriterSettings)
	registerJobRoutes(user, s.JobService)
	registerDiscoverRoutes(user, s.DiscoverService, s.DiscoverSettings)
	registerApplyRoutes(user, s.ApplyService)
	registerHistoryRoutes(user, s.HistoryService)
	user.GET("/dashboard", wrapHandler(dashboard.NewDashboardController(s.DashboardService).Get))
	user.GET("/onboarding", wrapHandler(onboarding.NewOnboardingController(s.OnboardingService).GetStatus))
	registerNotificationRoutes(user, s.NotificationService)
	registerExtensionTokenRoutes(user, s.ExtensionService, s.ApplyService)
	user.GET("/plan", wrapHandler(plan.NewPlanController(s.PlanService).Get))
	accounts := account.NewAccountController(s.AccountService, s.AuthSettings.CookieSecure)
	user.GET("/account/export", wrapHandler(accounts.Export))
	user.POST("/account/delete", wrapHandler(accounts.Delete))
	user.GET("/payments", wrapHandler(payments.Mine))
	user.GET("/payments/offers", wrapHandler(payments.Offers))
	user.POST("/payments/quote", wrapHandler(payments.Quote))
	user.POST("/payments", wrapHandler(payments.Start))
	user.POST("/payments/:id/check", wrapHandler(payments.Check))

	// the browser extension: an extension token or the session cookie, and a plan that has it at every call
	ext := v1.Group("/extension", ExtensionAuthMiddleware(s.AuthService, s.ExtensionService), RateLimitByUser(s.RateLimit),
		RequireFeature(s.PlanService, featureenum.EXTENSION))
	registerExtensionRoutes(ext, s.ExtensionService, s.ApplyService)
}

func registerHistoryRoutes(user *gin.RouterGroup, s history.HistoryService) {
	ctrl := history.NewHistoryController(s)

	user.GET("/applications", wrapHandler(ctrl.ListApplications))
	user.GET("/applications/export.csv", wrapHandler(ctrl.ExportCSV))
	user.GET("/applications/stats", wrapHandler(ctrl.GetStats))
	user.GET("/applications/:id", wrapHandler(ctrl.GetApplication))
	user.GET("/applications/:id/screenshots/:which", wrapHandler(ctrl.GetScreenshot))
	user.POST("/applications/:id/status", wrapHandler(ctrl.ChangeStatus))
}

func registerNotificationRoutes(user *gin.RouterGroup, s notification.NotificationService) {
	ctrl := notification.NewNotificationController(s)

	user.GET("/notifications/settings", wrapHandler(ctrl.GetSettings))
	user.POST("/notifications/settings", wrapHandler(ctrl.UpdateSettings))
	user.POST("/notifications/telegram/link", wrapHandler(ctrl.StartTelegramLink))
	user.DELETE("/notifications/telegram/link", wrapHandler(ctrl.UnlinkTelegram))
	user.POST("/notifications/telegram/test", wrapHandler(ctrl.SendTest))
}

// registerExtensionTokenRoutes: managing tokens needs a real login session.
func registerExtensionTokenRoutes(user *gin.RouterGroup, s extension.ExtensionService, a apply.ApplyService) {
	ctrl := extension.NewExtensionController(s, a)

	user.POST("/extension/tokens", wrapHandler(ctrl.CreateToken))
	user.GET("/extension/tokens", wrapHandler(ctrl.ListTokens))
	user.DELETE("/extension/tokens/:id", wrapHandler(ctrl.RevokeToken))
}

func registerExtensionRoutes(ext *gin.RouterGroup, s extension.ExtensionService, a apply.ApplyService) {
	ctrl := extension.NewExtensionController(s, a)

	ext.GET("/queue", wrapHandler(ctrl.ListQueue))
	ext.GET("/queue/:id/fill-data", wrapHandler(ctrl.FillData))
	ext.GET("/queue/:id/resume", wrapHandler(ctrl.Resume))
	ext.POST("/queue/:id/complete", wrapHandler(ctrl.Complete))
	ext.POST("/queue/:id/resolve", wrapHandler(ctrl.Resolve))
	ext.GET("/lookup", wrapHandler(ctrl.Lookup))
}

func registerApplyRoutes(user *gin.RouterGroup, s apply.ApplyService) {
	ctrl := apply.NewApplyController(s)

	user.GET("/apply/queue", wrapHandler(ctrl.ListUpcoming))
	user.POST("/apply/dry-run/:matchId", wrapHandler(ctrl.DryRun))
	user.POST("/apply/submit/:matchId", wrapHandler(ctrl.SubmitNow))
	user.GET("/manual-apply", wrapHandler(ctrl.ListManual))
	user.GET("/manual-apply/:id", wrapHandler(ctrl.GetManualItem))
	user.GET("/manual-apply/:id/details", wrapHandler(ctrl.GetManualDetails))
	user.GET("/manual-apply/:id/screenshot", wrapHandler(ctrl.GetScreenshot))
	user.GET("/manual-apply/:id/resume", wrapHandler(ctrl.GetManualResume))
	user.POST("/manual-apply/:id/applied", wrapHandler(ctrl.MarkManualApplied))
	user.POST("/manual-apply/:id/skip", wrapHandler(ctrl.SkipManualItem))
	user.POST("/manual-apply/:id/snooze", wrapHandler(ctrl.SnoozeManualItem))
	user.GET("/questions", wrapHandler(ctrl.ListQuestions))
	user.POST("/questions/:id/answer", wrapHandler(ctrl.AnswerQuestion))
}

func registerTailorRoutes(user *gin.RouterGroup, s tailor.TailorService, settings tailor.Settings) {
	ctrl := tailor.NewTailorController(s, settings)

	user.GET("/jobs/matched/:id/tailored", wrapHandler(ctrl.Get))
	user.GET("/jobs/matched/:id/tailored/pdf", wrapHandler(ctrl.PDF))
	user.POST("/jobs/matched/:id/tailor", wrapHandler(ctrl.Tailor))
	user.POST("/jobs/matched/:id/tailor/discard", wrapHandler(ctrl.Discard))
	user.POST("/jobs/matched/:id/tailor/approve", wrapHandler(ctrl.Approve))
	user.POST("/jobs/matched/:id/tailor/preview", wrapHandler(ctrl.Preview))
	user.POST("/jobs/matched/:id/tailor/edit", wrapHandler(ctrl.Edit))
}

func registerWriterRoutes(user *gin.RouterGroup, s writer.WriterService, settings writer.Settings) {
	ctrl := writer.NewWriterController(s, settings)

	user.GET("/writer/resumes", wrapHandler(ctrl.List))
	user.POST("/writer/resumes", wrapHandler(ctrl.Create))
	user.POST("/writer/preview", wrapHandler(ctrl.Preview))
	user.POST("/writer/reword", wrapHandler(ctrl.Reword))
	user.GET("/writer/resumes/:id", wrapHandler(ctrl.Get))
	user.POST("/writer/resumes/:id/save", wrapHandler(ctrl.Save))
	user.POST("/writer/resumes/:id/copy", wrapHandler(ctrl.Copy))
	user.POST("/writer/resumes/:id/delete", wrapHandler(ctrl.Delete))
	user.POST("/writer/resumes/:id/print", wrapHandler(ctrl.StartPrint))
	user.GET("/writer/resumes/:id/pdf", wrapHandler(ctrl.PDF))
	user.GET("/writer/resumes/:id/tex", wrapHandler(ctrl.Tex))
	user.POST("/writer/resumes/:id/use", wrapHandler(ctrl.Use))
}

func registerMatchingRoutes(user *gin.RouterGroup, s matching.MatchingService, approved matching.ApprovedLister) {
	ctrl := matching.NewMatchingController(s, approved)

	user.GET("/jobs/matched", wrapHandler(ctrl.ListMatches))
	user.GET("/jobs/matched/:id", wrapHandler(ctrl.GetMatch))
	user.POST("/jobs/matched/:id/open", wrapHandler(ctrl.OpenMatch))
	user.POST("/jobs/matched/:id/approve", wrapHandler(ctrl.ApproveMatch))
	user.POST("/jobs/matched/:id/reject", wrapHandler(ctrl.RejectMatch))
	user.GET("/jobs/skipped", wrapHandler(ctrl.ListSkipped))
	user.GET("/salary-bands", wrapHandler(ctrl.ListSalaryBands))
	user.POST("/salary-bands", wrapHandler(ctrl.SaveSalaryBand))
}

func registerCompanyRoutes(user *gin.RouterGroup, s company.CompanyService) {
	ctrl := company.NewCompanyController(s)

	user.GET("/companies", wrapHandler(ctrl.ListCompanies))
	user.POST("/companies", wrapHandler(ctrl.AddCompany))
	user.GET("/companies/:id", wrapHandler(ctrl.GetCompany))
	user.POST("/companies/:id/apply-mode", wrapHandler(ctrl.SetMyApplyMode))
}

func registerAdminCompanyRoutes(adminGroup *gin.RouterGroup, s company.CompanyService) {
	ctrl := company.NewCompanyController(s)

	adminGroup.POST("/companies/:id", wrapHandler(ctrl.UpdateCompany))
	adminGroup.POST("/companies/:id/crawl", wrapHandler(ctrl.CrawlNow))
}

func registerAdminPlanRoutes(adminGroup *gin.RouterGroup, s plan.PlanService) {
	ctrl := plan.NewPlanController(s)

	adminGroup.GET("/plans", wrapHandler(ctrl.List))
	adminGroup.POST("/users/:id/plan", wrapHandler(ctrl.Set))
}

func registerJobRoutes(user *gin.RouterGroup, s job.JobService) {
	ctrl := job.NewJobController(s)

	user.GET("/jobs/:id", wrapHandler(ctrl.GetJob))
}

func registerDiscoverRoutes(user *gin.RouterGroup, s discover.DiscoverService, settings discover.Settings) {
	ctrl := discover.NewDiscoverController(s, settings)

	user.GET("/discover/jobs", wrapHandler(ctrl.List))
	user.GET("/discover/jobs/:id", wrapHandler(ctrl.Get))
	user.GET("/discover/jobs/:id/compare", wrapHandler(ctrl.Compare))
	user.POST("/discover/jobs/:id/open", wrapHandler(ctrl.Open))
	user.POST("/discover/jobs/:id/save", wrapHandler(ctrl.Save))
	user.POST("/discover/jobs/:id/unsave", wrapHandler(ctrl.Unsave))
	user.POST("/discover/jobs/:id/pick", wrapHandler(ctrl.Pick))
	user.POST("/discover/jobs/:id/review", wrapHandler(ctrl.Review))
	user.POST("/discover/jobs/:id/draft", wrapHandler(ctrl.Draft))
	user.POST("/discover/jobs/:id/referral", wrapHandler(ctrl.AskReferral))
	user.POST("/discover/jobs/:id/referral/rewrite", wrapHandler(ctrl.RewriteReferral))
	user.POST("/discover/jobs/:id/referral/texts", wrapHandler(ctrl.EditReferral))
	user.POST("/discover/jobs/:id/referral/person", wrapHandler(ctrl.MarkPerson))
	user.POST("/discover/check", wrapHandler(ctrl.Check))
	user.GET("/discover/followed", wrapHandler(ctrl.Followed))
	user.POST("/discover/companies/:id/follow", wrapHandler(ctrl.Follow))
	user.POST("/discover/companies/:id/unfollow", wrapHandler(ctrl.Unfollow))
}

func registerSearchProfileRoutes(user *gin.RouterGroup, s searchprofile.SearchProfileService) {
	ctrl := searchprofile.NewSearchProfileController(s)

	user.GET("/search-options", wrapHandler(ctrl.GetSearchOptions))
	user.GET("/search-profiles", wrapHandler(ctrl.ListSearchProfiles))
	user.POST("/search-profiles", wrapHandler(ctrl.CreateSearchProfile))
	user.GET("/search-profiles/:id", wrapHandler(ctrl.GetSearchProfile))
	user.POST("/search-profiles/:id", wrapHandler(ctrl.UpdateSearchProfile))
	user.DELETE("/search-profiles/:id", wrapHandler(ctrl.DeleteSearchProfile))
}

func registerControlRoutes(user *gin.RouterGroup, s control.ControlService) {
	ctrl := control.NewControlController(s)

	user.GET("/controls", wrapHandler(ctrl.GetControls))
	user.POST("/controls", wrapHandler(ctrl.UpdateControls))
	user.POST("/controls/start", wrapHandler(ctrl.Start))
	user.POST("/controls/pause", wrapHandler(ctrl.Pause))
	user.POST("/controls/stop", wrapHandler(ctrl.Stop))
}

func registerHealthCheckRoutes(r *gin.Engine, s health.HealthService) {
	ctrl := health.NewHealthController(s)

	r.GET("/health", wrapHandler(ctrl.GetHealth))
}

func registerAuthRoutes(v1 *gin.RouterGroup, s auth.AuthService, settings auth.Settings, authMiddleware gin.HandlerFunc) {
	ctrl := auth.NewAuthController(s, settings)
	authGroup := v1.Group("/auth")

	authGroup.GET("/login", wrapHandler(ctrl.Login))
	authGroup.GET("/config", wrapHandler(ctrl.Config))
	authGroup.GET("/callback", wrapHandler(ctrl.Callback))
	authGroup.POST("/logout", authMiddleware, wrapHandler(ctrl.Logout))
	authGroup.GET("/me", authMiddleware, wrapHandler(ctrl.GetMe))
}

func registerAdminRoutes(adminGroup *gin.RouterGroup, s admin.AdminService) {
	ctrl := admin.NewAdminController(s)

	adminGroup.POST("/invites", wrapHandler(ctrl.CreateInvite))
	adminGroup.GET("/invites", wrapHandler(ctrl.ListInvites))
	adminGroup.DELETE("/invites/:id", wrapHandler(ctrl.RevokeInvite))
	adminGroup.GET("/users", wrapHandler(ctrl.ListUsers))
	adminGroup.POST("/users/:id/role", wrapHandler(ctrl.UpdateUserRole))
	adminGroup.POST("/users/:id/status", wrapHandler(ctrl.UpdateUserStatus))
}

func registerProfileRoutes(user *gin.RouterGroup, s profile.ProfileService) {
	ctrl := profile.NewProfileController(s)

	user.GET("/profile", wrapHandler(ctrl.GetProfile))
	user.POST("/profile", wrapHandler(ctrl.SaveProfile))
}

func registerAnswerRoutes(user *gin.RouterGroup, s answer.AnswerService) {
	ctrl := answer.NewAnswerController(s)

	user.GET("/answers", wrapHandler(ctrl.ListAnswers))
	user.POST("/answers", wrapHandler(ctrl.SaveAnswer))
	user.DELETE("/answers/:key", wrapHandler(ctrl.DeleteAnswer))
}

func registerSkillYearRoutes(user *gin.RouterGroup, s skillyear.SkillYearService) {
	ctrl := skillyear.NewSkillYearController(s)

	user.GET("/skill-years", wrapHandler(ctrl.ListSkillYears))
	user.POST("/skill-years", wrapHandler(ctrl.SaveSkillYears))
}

func registerSkillRoutes(user *gin.RouterGroup) {
	ctrl := skill.NewSkillController()

	user.GET("/skills", wrapHandler(ctrl.SearchSkills))
}

func registerResumeRoutes(user *gin.RouterGroup, s resume.ResumeService, settings resume.Settings) {
	ctrl := resume.NewResumeController(s, settings)

	user.GET("/resumes", wrapHandler(ctrl.ListResumes))
	user.POST("/resumes", wrapHandler(ctrl.UploadResume))
	user.GET("/resumes/:id", wrapHandler(ctrl.GetResume))
	user.POST("/resumes/:id", wrapHandler(ctrl.UpdateResume))
	user.DELETE("/resumes/:id", wrapHandler(ctrl.DeleteResume))
	user.POST("/resumes/:id/file", wrapHandler(ctrl.ReplaceFile))
	user.POST("/resumes/:id/confirm", wrapHandler(ctrl.ConfirmResume))
	user.POST("/resumes/:id/skills", wrapHandler(ctrl.ConfirmSkills))
	user.POST("/resumes/:id/focus", wrapHandler(ctrl.UpdateFocus))
	user.POST("/resumes/:id/versions/:versionId/ats", wrapHandler(ctrl.RecheckAts))
	user.GET("/resumes/:id/builder", wrapHandler(ctrl.StartBuilder))
	user.POST("/resumes/:id/builder/rewrite", wrapHandler(ctrl.RewriteForBuilder))
	user.POST("/resumes/:id/builder/preview", wrapHandler(ctrl.PreviewBuilder))
	user.POST("/resumes/:id/builder/save", wrapHandler(ctrl.SaveBuilder))
	user.GET("/resumes/:id/view", wrapHandler(ctrl.ViewResume))
	user.GET("/resumes/:id/versions/:versionId/view", wrapHandler(ctrl.ViewVersion))
}

func wrapHandler(f func(c *gin.Context) httperror.AppError) gin.HandlerFunc {
	return func(c *gin.Context) {
		err := f(c)
		if err != nil {
			abortWithError(c, err)
			return
		}
	}
}

func abortWithError(c *gin.Context, err httperror.AppError) {
	if err.Code >= http.StatusInternalServerError {
		errorreport.CaptureMessage(c.Request.Context(), err.Message, map[string]string{"route": c.FullPath(), "method": c.Request.Method})
	}

	c.AbortWithStatusJSON(err.Code, gin.H{"code": err.Code, "message": err.Message, "errorCode": httperror.GetErrorCode(err.Code)})
}

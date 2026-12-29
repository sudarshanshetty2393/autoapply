package internal

import (
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/apply"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/dashboard"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/discover"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/extension"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/history"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/maintenance"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/matching"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/notification"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/payment"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/plan"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/searchprofile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/site"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/tailor"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/writer"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/atsenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/featureenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/productenum"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/applier"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/browser"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/cashfree"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/google"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/llm"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/telegram"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/logger"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/ats"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
)

// InfraServices holds outside clients and config values that services need.
type InfraServices struct {
	ServiceName       string
	GoogleClient      google.GoogleClient
	Cipher            *crypto.Cipher
	AuthSettings      auth.Settings
	FileStorage       storage.FileStorage
	JobQueue          queue.JobQueue
	PdfExtractor      pdftext.Extractor
	ResumeSettings    resume.Settings
	MaxAnswerLength   int
	MaxSkillYears     int
	SearchSettings    searchprofile.Settings
	ControlSettings   control.Settings
	SourceRegistry    *source.Registry
	CompanySettings   company.Settings
	LLMRouter         *llm.Router
	MatchingSettings  matching.Settings
	ApplierRegistry   *applier.Registry
	BrowserPool       browser.Pool
	TailorSettings    tailor.Settings
	WriterSettings    writer.Settings
	DiscoverSettings  discover.Settings
	SiteSettings      site.Settings
	ApplySettings     apply.Settings
	ApplyJobTimeout   time.Duration
	CrawlJobTimeout   time.Duration
	TelegramClient    telegram.TelegramClient
	NotifySettings    notification.Settings
	HistorySettings   history.Settings
	ExtensionSettings extension.Settings
	RateLimit         config.RateLimitConfig
	CleanupSettings   maintenance.Settings
	DashboardSettings dashboard.Settings
	PlanSettings      plan.Settings
	CashfreeClient    cashfree.Client
	PaymentSettings   payment.Settings
}

func NewInfraServices(c *config.Config, db *gorm.DB) (InfraServices, error) {
	cipher, err := crypto.NewCipher(c.Crypto.Keys, c.Crypto.ActiveKeyVersion)
	if err != nil {
		return InfraServices{}, fmt.Errorf("%w (set CRYPTO_KEYS; generate a key with: go run cmd/main.go crypto genkey)", err)
	}

	location, err := time.LoadLocation(c.Timezone)
	if err != nil {
		return InfraServices{}, fmt.Errorf("invalid TIMEZONE %q: %w", c.Timezone, err)
	}

	planSettings, err := newPlanSettings(c.Plan, location)
	if err != nil {
		return InfraServices{}, err
	}

	jobQueue, err := queue.NewJobQueue(db)
	if err != nil {
		return InfraServices{}, fmt.Errorf("creating job queue: %w", err)
	}
	jobQueue = queue.WithWakeUps(jobQueue, c.Worker.WakeURL, c.Worker.WakeToken)

	return InfraServices{
		ServiceName:  c.ServiceName,
		GoogleClient: google.NewGoogleClient(c.Google, c.GoogleIssuerURL()),
		Cipher:       cipher,
		AuthSettings: auth.Settings{
			SessionTTL:   time.Duration(c.Auth.SessionTTLHours) * time.Hour,
			CookieSecure: c.Auth.CookieSecure,
			WebBaseURL:   c.Auth.WebBaseURL,
			AdminEmails:  common.SplitList(c.Auth.AdminEmails),
			BotEnabled:   c.Apply.BotEnabled,
		},
		FileStorage: storage.NewS3Storage(c.Storage),
		JobQueue:    jobQueue,
		PdfExtractor: pdftext.Extractor{
			BinPath: c.Resume.PdftotextPath,
			Timeout: time.Duration(c.Resume.ExtractTimeoutSeconds) * time.Second,
		},
		ResumeSettings: newResumeSettings(c.Resume, location),
		TailorSettings: tailor.Settings{
			PrintMaxAttempts: c.Resume.TailorPrintMaxAttempts,
			MaxBodyBytes:     int64(c.Resume.BuilderMaxBodyKB) * bytesPerKB,
		},
		WriterSettings: newWriterSettings(c, location),
		DiscoverSettings: discover.Settings{
			DefaultDays: c.Discover.DefaultDays, SeenDays: c.Discover.SeenDays, PageSize: c.Discover.PageSize,
			FitWeight: c.Match.FitWeight, WebBaseURL: c.Auth.WebBaseURL,
			AlertMinFit: c.Notify.FollowedMinFit, AlertJobs: c.Notify.FollowedJobs, MaxTextChars: c.Discover.MaxTextChars,
			Referral: referralSettings(c),
		},
		SiteSettings:     newSiteSettings(c),
		MaxAnswerLength:  c.Resume.MaxAnswerLength,
		MaxSkillYears:    c.Resume.MaxSkillYears,
		SearchSettings:   newSearchSettings(c.Search),
		SourceRegistry:   newSourceRegistry(c.Crawl),
		CompanySettings:  newCompanySettings(c.Crawl),
		LLMRouter:        newLLMRouter(c),
		MatchingSettings: newMatchingSettings(c),

		ApplierRegistry:   newApplierRegistry(c),
		BrowserPool:       browser.NewPool(c.Browser),
		ApplySettings:     newApplySettings(c),
		ApplyJobTimeout:   time.Duration(c.Apply.JobTimeoutSeconds) * time.Second,
		CrawlJobTimeout:   time.Duration(c.Crawl.JobTimeoutSeconds) * time.Second,
		TelegramClient:    telegram.NewTelegramClient(c.Telegram),
		NotifySettings:    newNotifySettings(c),
		HistorySettings:   newHistorySettings(c),
		ExtensionSettings: newExtensionSettings(c),
		RateLimit:         c.RateLimit,
		CleanupSettings:   newCleanupSettings(c),
		PlanSettings:      planSettings,
		CashfreeClient:    cashfree.NewClient(c.Cashfree),
		PaymentSettings:   newPaymentSettings(c, location),
		DashboardSettings: dashboard.Settings{ChartDays: c.Dashboard.ChartDays, ListItems: c.Dashboard.ListItems, DefaultTimezone: c.Timezone},

		ControlSettings: control.Settings{
			DefaultDryRun:                 c.Controls.DefaultDryRun,
			DefaultDailyLimit:             c.Controls.DefaultDailyLimit,
			DefaultPerCompanyMonthlyLimit: c.Controls.DefaultPerCompanyMonthlyLimit,
			DefaultMaxPerHour:             c.Controls.DefaultMaxPerHour,
			DefaultActiveHoursStart:       c.Controls.DefaultActiveHoursStart,
			DefaultActiveHoursEnd:         c.Controls.DefaultActiveHoursEnd,
			DefaultTimezone:               c.Timezone,
			MaxDailyLimit:                 c.Controls.MaxDailyLimit,
			MaxPerHourLimit:               c.Controls.MaxPerHourLimit,
			MaxPerCompanyMonthlyLimit:     c.Controls.MaxPerCompanyMonthlyLimit,
			SubmitEnabled:                 c.Apply.SubmitEnabled,
		},
	}, nil
}

// newLLMRouter builds the providers in the order set by LLM_ANALYZEPROVIDERS / LLM_MAPFIELDPROVIDERS.
func newLLMRouter(c *config.Config) *llm.Router {
	timeout := time.Duration(c.LLM.RequestTimeoutSeconds) * time.Second

	gemini := llm.NewGemini(llm.GeminiConfig{
		APIKey: c.LLM.GeminiAPIKey, BaseURL: c.LLM.GeminiBaseURL, Model: c.LLM.GeminiModel,
		EmbeddingModel: c.LLM.GeminiEmbeddingModel, Dimensions: c.LLM.EmbeddingDimensions, RPM: c.LLM.GeminiRPM,
		Timeout: timeout, MaxJdChars: c.LLM.MaxJdChars, Temperature: c.LLM.Temperature,
	})
	claude := llm.NewClaude(llm.ClaudeConfig{
		APIKey: c.LLM.AnthropicAPIKey, Model: c.LLM.AnthropicModel, RPM: c.LLM.AnthropicRPM,
		Timeout: timeout, MaxRetries: c.LLM.MaxRetries, MaxJdChars: c.LLM.MaxJdChars,
	})
	providers := map[string]llm.LLM{
		"gemini": gemini,
		"groq": llm.NewGroq(llm.GroqConfig{
			APIKey: c.LLM.GroqAPIKey, BaseURL: c.LLM.GroqBaseURL, Model: c.LLM.GroqModel, RPM: c.LLM.GroqRPM,
			Timeout: timeout, MaxJdChars: c.LLM.MaxJdChars, Temperature: c.LLM.Temperature,
		}),
		"deepseek": llm.NewGroq(llm.GroqConfig{
			Name: "deepseek", APIKey: c.LLM.DeepSeekAPIKey, BaseURL: c.LLM.DeepSeekBaseURL, Model: c.LLM.DeepSeekModel,
			RPM: c.LLM.DeepSeekRPM, Timeout: timeout, MaxJdChars: c.LLM.MaxJdChars, Temperature: c.LLM.Temperature,
		}),
		"claude": claude,
	}

	// each Groq fallback model is its own provider (own daily limit, own cooldown)
	fallbacks := []llm.LLM{}
	for _, model := range common.SplitList(c.LLM.GroqFallbackModels) {
		fallbacks = append(fallbacks, llm.NewGroq(llm.GroqConfig{
			Name: "groq:" + model, APIKey: c.LLM.GroqAPIKey, BaseURL: c.LLM.GroqBaseURL, Model: model,
			RPM: c.LLM.GroqFallbackRPM, Timeout: timeout, MaxJdChars: c.LLM.MaxJdChars, Temperature: c.LLM.Temperature,
		}))
	}

	pick := func(order string) []llm.LLM {
		list := []llm.LLM{}
		for _, name := range common.SplitList(order) {
			if strings.EqualFold(name, "groqfallback") {
				list = append(list, fallbacks...)
			} else if p, ok := providers[strings.ToLower(name)]; ok {
				list = append(list, p)
			}
		}
		return list
	}

	router := llm.NewRouter(pick(c.LLM.AnalyzeProviders), pick(c.LLM.MapFieldProviders), gemini, c.Match.MaxSuggestedSkills,
		time.Duration(c.LLM.RateLimitSnoozeSec)*time.Second).WithResumeChars(c.LLM.MaxResumeChars).
		WithResumeSkills(c.Resume.MaxSkills).
		WithPeople(claude).
		WithMaxCooldown(time.Duration(c.LLM.MaxCooldownMinutes) * time.Minute).
		WithTimeoutCooldown(time.Duration(c.LLM.TimeoutCooldownMinutes) * time.Minute)

	logger.GetLogger().Infof("AI providers in order: %s", strings.Join(router.AnalyzerNames(), ", "))

	return router
}

const bytesPerKB = 1024

func newResumeSettings(c config.ResumeConfig, location *time.Location) resume.Settings {
	return resume.Settings{
		MaxFileSizeBytes:   int64(c.MaxFileSizeMB) * resume.BytesPerMB,
		LockDuration:       time.Duration(c.LockHours) * time.Hour,
		MaxNameLength:      c.MaxNameLength,
		MaxRoleTags:        c.MaxRoleTags,
		MaxSkills:          c.MaxSkills,
		ExtractMaxAttempts: c.ExtractMaxAttempts,
		DescribeBatch:      c.DescribeBatch,
		Location:           location,
		Ats: resume.AtsSettings{
			DemandDays:     c.AtsDemandDays,
			MinMatches:     c.AtsMinMatches,
			CategorySample: c.AtsCategorySample,
			Keywords:       c.AtsKeywords,
			MinSkillShare:  c.AtsMinSkillShare,
			MaxTries:       c.AtsMaxTries,
			RecheckAfter:   time.Duration(c.AtsRecheckSeconds) * time.Second,
			Scale:          ats.Scale{Max: c.AtsMaxScore, StrongFrom: c.AtsStrongFrom, AlmostFrom: c.AtsAlmostFrom},
		},
		Builder: resume.BuilderSettings{
			MaxBodyBytes: int64(c.BuilderMaxBodyKB) * bytesPerKB,
		},
	}
}

func newSearchSettings(c config.SearchConfig) searchprofile.Settings {
	return searchprofile.Settings{
		DefaultName:               c.DefaultName,
		DefaultJobCategories:      common.SplitList(c.DefaultJobCategories),
		DefaultTargetRoles:        common.SplitList(c.DefaultTargetRoles),
		DefaultExcludedTitleWords: common.SplitList(c.DefaultExcludedTitleWords),
		DefaultMinCtcLpa:          c.DefaultMinCtcLpa,
		DefaultUnknownSalaryRule:  c.DefaultUnknownSalaryRule,
		DefaultExperienceBand:     c.DefaultExperienceBand,
		DefaultPlaces:             common.SplitList(c.DefaultPlaces),
		DefaultWorkModes:          common.SplitList(c.DefaultWorkModes),
		DefaultFreshnessDays:      c.DefaultFreshnessDays,
		DefaultApplyMode:          c.DefaultApplyMode,
		DefaultAutoApplyMinScore:  c.DefaultAutoApplyMinScore,
		DefaultMinMatchScore:      c.DefaultMinMatchScore,
		DefaultWeights: searchprofile.Weights{
			Role: c.DefaultWeightRole, MustHave: c.DefaultWeightMustHave,
			NiceToHave: c.DefaultWeightNiceToHave, Similarity: c.DefaultWeightSimilarity,
		},
		MaxListItems:     c.MaxListItems,
		MaxFreshnessDays: c.MaxFreshnessDays,
	}
}

func newApplierRegistry(c *config.Config) *applier.Registry {
	return applier.NewRegistry(applier.Settings{
		PageTimeout:       time.Duration(c.Browser.PageTimeoutSeconds) * time.Second,
		ActionTimeout:     time.Duration(c.Browser.ActionTimeoutSeconds) * time.Second,
		Settle:            time.Duration(c.Browser.SettleMs) * time.Millisecond,
		OptionWait:        time.Duration(c.Browser.OptionWaitMs) * time.Millisecond,
		ScreenshotQuality: c.Browser.ScreenshotQuality,
		MaxOptions:        c.Browser.MaxOptions,
		SubmitWait:        time.Duration(c.Apply.SubmitWaitSeconds) * time.Second,
	})
}

func newApplySettings(c *config.Config) apply.Settings {
	return apply.Settings{
		BotEnabled:           c.Apply.BotEnabled,
		SubmitEnabled:        c.Apply.SubmitEnabled,
		MinGap:               time.Duration(c.Apply.MinGapSeconds) * time.Second,
		MaxGap:               time.Duration(c.Apply.MaxGapSeconds) * time.Second,
		MaxAttempts:          c.Apply.MaxAttempts,
		StaleAfter:           time.Duration(c.Apply.StaleAttemptMinutes) * time.Minute,
		CompanyLimitWindow:   time.Duration(c.Apply.CompanyLimitDays) * 24 * time.Hour,
		AnswerMatchThreshold: c.Apply.AnswerMatchThreshold,
		MaxQuestionLength:    c.Apply.MaxQuestionLength,
		MaxListItems:         c.Apply.MaxListItems,
		UnsupportedPerTick:   c.Apply.UnsupportedPerTick,
		ManualParkPerTick:    c.Apply.ManualParkPerTick,
		MaxNewAnswers:        c.Extension.MaxNewAnswers,
		ExtensionAnswerTime:  time.Duration(c.Extension.AnswerSeconds) * time.Second,
		BlocksBeforeManual:   c.Apply.BlocksBeforeManual,
		ManualArchiveAfter:   time.Duration(c.Apply.ManualArchiveDays) * 24 * time.Hour,
		LiveFailureStop:      c.Apply.LiveFailureStop,
		ManualSnoozeDays:     c.Apply.ManualSnoozeDays,
	}
}

func newNotifySettings(c *config.Config) notification.Settings {
	return notification.Settings{
		BotEnabled:          c.Apply.BotEnabled,
		LinkCodeTTL:         time.Duration(c.Telegram.LinkCodeTTLMinutes) * time.Minute,
		SendMaxAttempts:     c.Telegram.SendMaxAttempts,
		DefaultDailySummary: c.Notify.DefaultDailySummary,
		DefaultSummaryHour:  c.Notify.DefaultSummaryHour,
		DefaultOnApplied:    c.Notify.DefaultOnApplied,
		DefaultOnQueue:      c.Notify.DefaultOnQueue,
		DefaultOnFailure:    c.Notify.DefaultOnFailure,
		DefaultOnFollowed:   c.Notify.DefaultOnFollowed,
		DefaultTimezone:     c.Timezone,
		SummaryManualItems:  c.Notify.SummaryManualItems,
	}
}

func newExtensionSettings(c *config.Config) extension.Settings {
	return extension.Settings{
		TokenTTL:      time.Duration(c.Extension.TokenTTLDays) * 24 * time.Hour,
		MaxTokens:     c.Extension.MaxTokens,
		MaxNameLength: c.Extension.MaxNameLength,
	}
}

func newHistorySettings(c *config.Config) history.Settings {
	return history.Settings{
		MaxExportRows:   c.History.MaxExportRows,
		StatsDays:       c.History.StatsDays,
		MaxNoteLength:   c.History.MaxNoteLength,
		DefaultTimezone: c.Timezone,
	}
}

func newMatchingSettings(c *config.Config) matching.Settings {
	return matching.Settings{
		BotEnabled:         c.Apply.BotEnabled,
		TieMargin:          c.Match.TieMarginPoints,
		TitleSkipSamples:   c.Match.TitleSkipSamples,
		SimilarityFloor:    c.Match.SimilarityFloor,
		UsdToInr:           c.Match.UsdToInr,
		CompanyCooldown:    time.Duration(c.Match.CompanyCooldownDays) * 24 * time.Hour,
		JobsPerBatch:       c.Match.JobsPerBatch,
		RematchLookback:    time.Duration(c.Match.RematchLookbackDays) * 24 * time.Hour,
		MatchMaxAttempts:   c.Match.MaxAttempts,
		AnalyzeMaxAttempts: c.LLM.AnalyzeMaxAttempts,
		DefaultCompanyCap:  c.Controls.DefaultPerCompanyMonthlyLimit,
		RematchDebounce:    time.Duration(c.Match.RematchDebounceSec) * time.Second,
		FocusPoints:        c.Match.FocusPoints,
		PickMargin:         c.Match.ResumePickMargin,
		PickMax:            c.Match.ResumePickMax,
		FitWeight:          c.Match.FitWeight,
		FitMaxAttempts:     c.Match.FitMaxAttempts,
		FirstReviews:       c.Match.FirstReviews,
		ReviewDelay:        time.Duration(c.Match.ReviewDelaySecs) * time.Second,
	}
}

func newCleanupSettings(c *config.Config) maintenance.Settings {
	return maintenance.Settings{
		SessionKeep:      time.Duration(c.Cleanup.SessionKeepDays) * 24 * time.Hour,
		NotificationKeep: time.Duration(c.Cleanup.NotificationKeepDays) * 24 * time.Hour,
		TokenKeep:        time.Duration(c.Cleanup.TokenKeepDays) * 24 * time.Hour,
		ClosedJobKeep:    time.Duration(c.Cleanup.ClosedJobKeepDays) * 24 * time.Hour,
		JobDeleteBatch:   c.Cleanup.JobDeleteBatch,
		SkipKeep:         time.Duration(c.Cleanup.SkipKeepDays) * 24 * time.Hour,
		TitleSkipSamples: c.Match.TitleSkipSamples,
		SkipCountKeep:    time.Duration(c.Cleanup.SkipCountKeepDays) * 24 * time.Hour,
		TrimBatch:        c.Cleanup.TrimBatch,
		UsageKeep:        time.Duration(c.Cleanup.UsageKeepDays) * 24 * time.Hour,
		TailoredKeep:     time.Duration(c.Cleanup.TailoredKeepDays) * 24 * time.Hour,
		TailoredBatch:    c.Cleanup.TailoredBatch,
		ExpiredMatchKeep: time.Duration(c.Cleanup.ExpiredMatchKeepDays) * 24 * time.Hour,
		PeopleKeep:       time.Duration(c.Referral.KeepDays) * 24 * time.Hour,
	}
}

func newSourceRegistry(c config.CrawlConfig) *source.Registry {
	fetcher := source.NewFetcher(source.FetcherConfig{
		UserAgent:           c.UserAgent,
		Timeout:             time.Duration(c.HTTPTimeoutSeconds) * time.Second,
		HostRatePerSecond:   c.HostRatePerSecond,
		HostBurst:           c.HostBurst,
		MaxBodyBytes:        int64(c.MaxBodyMB) * resume.BytesPerMB,
		RespectRobots:       c.RespectRobots,
		BusyRetries:         c.BusyRetries,
		BusyWait:            time.Duration(c.BusyWaitSeconds) * time.Second,
		BusyMaxWait:         time.Duration(c.BusyMaxWaitSeconds) * time.Second,
		BusyMinRate:         c.BusyMinRatePerSecond,
		BusyRecover:         time.Duration(c.BusyRecoverMinutes) * time.Minute,
		DetailReserve:       time.Duration(c.DetailReserveSeconds) * time.Second,
		SharedPaceDomains:   splitList(c.SharedPaceDomains),
		SharedRatePerSecond: c.SharedRatePerSecond,
	})

	return source.NewRegistry(fetcher, source.Settings{
		MaxDetailsPerCrawl: c.MaxDetailsPerCrawl, WorkdayMaxDetails: c.WorkdayMaxDetails,
		WorkdayMaxPages: c.WorkdayMaxPages, Country: c.OwnSiteCountry,
	})
}

// splitList reads a comma-separated setting into its trimmed, lower-cased, non-empty items.
func splitList(raw string) []string {
	var items []string
	for _, part := range strings.Split(raw, ",") {
		if part = strings.ToLower(strings.TrimSpace(part)); part != "" {
			items = append(items, part)
		}
	}

	return items
}

func newWriterSettings(c *config.Config, location *time.Location) writer.Settings {
	return writer.Settings{
		MaxSourceBytes: c.Writer.MaxSourceKB * bytesPerKB, MaxTargetChars: c.Writer.MaxTargetChars,
		DemandFor: time.Duration(c.Writer.DemandMinutes) * time.Minute, PrintMaxAttempts: c.Writer.PrintMaxAttempts,
		MaxNameLength: c.Resume.MaxNameLength, Scale: newResumeSettings(c.Resume, location).Ats.Scale,
	}
}

func newCompanySettings(c config.CrawlConfig) company.Settings {
	return company.Settings{
		Interval:          time.Duration(c.IntervalHours) * time.Hour,
		MaxJobsPerCompany: c.MaxJobsPerCompany,
		MaxAttempts:       c.MaxAttempts,
		DueBatchSize:      c.DueBatchSize,
		DetectTimeout:     time.Duration(c.DetectTimeoutSeconds) * time.Second,
		PacedATS:          []atsenum.ATS{atsenum.WORKDAY},
		PacedInterval:     time.Duration(c.WorkdayIntervalHours) * time.Hour,
		PacedSpacing:      time.Duration(c.WorkdaySpacingMinutes) * time.Minute,
		FactsBatch:        c.FactsBatch,
		BlockedInterval:   time.Duration(c.BlockedRecheckDays) * 24 * time.Hour,
		FailedMaxInterval: time.Duration(c.FailedMaxHours) * time.Hour,
		UnseenKeep:        time.Duration(c.UnseenKeepDays) * 24 * time.Hour,
	}
}

func referralSettings(c *config.Config) discover.ReferralSettings {
	return discover.ReferralSettings{
		ShowPeople: c.Referral.ShowPeople, MinPeople: max(c.Referral.MinPeople, 1),
		Keep:           time.Duration(c.Referral.KeepDays) * 24 * time.Hour,
		Retry:          time.Duration(c.Referral.RetryHours) * time.Hour,
		SearchesPerAsk: c.Referral.SearchesPerAsk, MaxSearchesPerDay: c.Referral.MaxSearchesPerDay, Rewrites: c.Referral.Rewrites,
		Hidden: common.SplitList(strings.ToLower(c.Referral.HiddenProfiles)),
	}
}

func newPaymentSettings(c *config.Config, location *time.Location) payment.Settings {
	const day = 24 * time.Hour

	return payment.Settings{
		Enabled: c.Payment.Enabled, TestForAll: c.IsLocal(),
		Prices: map[productenum.Product]int{
			productenum.PRO: c.Payment.PricePro, productenum.PRO_PLUS: c.Payment.PriceProPlus, productenum.PACK: c.Payment.PricePack,
		},
		PlanDays: c.Payment.PlanDays,
		Pack: map[featureenum.Feature]int{
			featureenum.TAILORING: c.Payment.PackTailoring, featureenum.REFERRALS: c.Payment.PackReferrals,
		},
		OrderTime:  time.Duration(c.Payment.OrderMinutes) * time.Minute,
		SettleWait: time.Duration(c.Payment.SettleMinutes) * time.Minute,
		MaxPerHour: c.Payment.MaxPerHour, Remind: time.Duration(c.Payment.RemindDays) * day,
		MaxAhead: time.Duration(c.Plan.MaxDays) * day, WebBaseURL: strings.TrimRight(c.Auth.WebBaseURL, "/"), Location: location,
	}
}

func newSiteSettings(c *config.Config) site.Settings {
	return site.Settings{
		BaseURL: strings.TrimRight(c.Auth.WebBaseURL, "/"), Refresh: time.Duration(c.Site.RefreshMinutes) * time.Minute,
		SeenDays: c.Discover.SeenDays, JobsShown: c.Site.JobsShown, MinJobs: c.Site.MinJobs, MinComboJobs: c.Site.MinComboJobs,
		MinCompanyJobs: c.Site.MinCompanyJobs, TopSkills: c.Site.TopSkills, SignupOpen: c.Site.SignupOpen, SupportEmail: c.Site.SupportEmail,
	}
}

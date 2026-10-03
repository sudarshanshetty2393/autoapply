package internal

import (
	"fmt"
	"time"

	"gorm.io/gorm"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/company"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/control"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/resume"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/searchprofile"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/common"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/google"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/storage"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/queue"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/source"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/pdftext"
)

// InfraServices holds outside clients and config values that services need.
type InfraServices struct {
	ServiceName     string
	GoogleClient    google.GoogleClient
	Cipher          *crypto.Cipher
	AuthSettings    auth.Settings
	FileStorage     storage.FileStorage
	JobQueue        queue.JobQueue
	PdfExtractor    pdftext.Extractor
	ResumeSettings  resume.Settings
	MaxAnswerLength int
	MaxSkillYears   int
	SearchSettings  searchprofile.Settings
	ControlSettings control.Settings
	SourceRegistry  *source.Registry
	CompanySettings company.Settings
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

	jobQueue, err := queue.NewJobQueue(db)
	if err != nil {
		return InfraServices{}, fmt.Errorf("creating job queue: %w", err)
	}

	return InfraServices{
		ServiceName:  c.ServiceName,
		GoogleClient: google.NewGoogleClient(c.Google),
		Cipher:       cipher,
		AuthSettings: auth.Settings{
			SessionTTL:           time.Duration(c.Auth.SessionTTLHours) * time.Hour,
			CookieSecure:         c.Auth.CookieSecure,
			PostLoginRedirectURL: c.Auth.PostLoginRedirectURL,
			BootstrapAdminEmail:  c.Auth.BootstrapAdminEmail,
			DevLoginEnabled:      c.IsDevLoginEnabled(),
		},
		FileStorage: storage.NewR2Storage(c.Storage),
		JobQueue:    jobQueue,
		PdfExtractor: pdftext.Extractor{
			BinPath: c.Resume.PdftotextPath,
			Timeout: time.Duration(c.Resume.ExtractTimeoutSeconds) * time.Second,
		},
		ResumeSettings: resume.Settings{
			MaxResumes:         c.Resume.MaxResumes,
			MaxFileSizeBytes:   int64(c.Resume.MaxFileSizeMB) * resume.BytesPerMB,
			LockDuration:       time.Duration(c.Resume.LockHours) * time.Hour,
			MaxNameLength:      c.Resume.MaxNameLength,
			MaxRoleTags:        c.Resume.MaxRoleTags,
			MaxSkills:          c.Resume.MaxSkills,
			ExtractMaxAttempts: c.Resume.ExtractMaxAttempts,
			Location:           location,
		},
		MaxAnswerLength: c.Resume.MaxAnswerLength,
		MaxSkillYears:   c.Resume.MaxSkillYears,
		SearchSettings:  newSearchSettings(c.Search),
		SourceRegistry: source.NewRegistry(source.NewFetcher(source.FetcherConfig{
			UserAgent:         c.Crawl.UserAgent,
			Timeout:           time.Duration(c.Crawl.HTTPTimeoutSeconds) * time.Second,
			HostRatePerSecond: c.Crawl.HostRatePerSecond,
			HostBurst:         c.Crawl.HostBurst,
			MaxBodyBytes:      int64(c.Crawl.MaxBodyMB) * resume.BytesPerMB,
			RespectRobots:     c.Crawl.RespectRobots,
		})),
		CompanySettings: company.Settings{
			Interval:          time.Duration(c.Crawl.IntervalHours) * time.Hour,
			MaxJobsPerCompany: c.Crawl.MaxJobsPerCompany,
			MaxAttempts:       c.Crawl.MaxAttempts,
			DueBatchSize:      c.Crawl.DueBatchSize,
			DetectTimeout:     time.Duration(c.Crawl.DetectTimeoutSeconds) * time.Second,
		},
		ControlSettings: control.Settings{
			DefaultDryRun:                 c.Controls.DefaultDryRun,
			DefaultDailyLimit:             c.Controls.DefaultDailyLimit,
			DefaultPerCompanyMonthlyLimit: c.Controls.DefaultPerCompanyMonthlyLimit,
			DefaultMaxPerHour:             c.Controls.DefaultMaxPerHour,
			DefaultActiveHoursStart:       c.Controls.DefaultActiveHoursStart,
			DefaultActiveHoursEnd:         c.Controls.DefaultActiveHoursEnd,
			DefaultRunEveryHours:          c.Controls.DefaultRunEveryHours,
			DefaultTimezone:               c.Timezone,
			MaxDailyLimit:                 c.Controls.MaxDailyLimit,
			MaxPerHourLimit:               c.Controls.MaxPerHourLimit,
			MaxPerCompanyMonthlyLimit:     c.Controls.MaxPerCompanyMonthlyLimit,
		},
	}, nil
}

func newSearchSettings(c config.SearchConfig) searchprofile.Settings {
	return searchprofile.Settings{
		DefaultName:               c.DefaultName,
		DefaultTargetRoles:        common.SplitList(c.DefaultTargetRoles),
		DefaultExcludedTitleWords: common.SplitList(c.DefaultExcludedTitleWords),
		DefaultMinCtcLpa:          c.DefaultMinCtcLpa,
		DefaultUnknownSalaryRule:  c.DefaultUnknownSalaryRule,
		DefaultExperienceMinYears: c.DefaultExperienceMinYears,
		DefaultExperienceMaxYears: c.DefaultExperienceMaxYears,
		DefaultLocations:          common.SplitList(c.DefaultLocations),
		DefaultWorkModes:          common.SplitList(c.DefaultWorkModes),
		DefaultSources:            common.SplitList(c.DefaultSources),
		DefaultFreshnessDays:      c.DefaultFreshnessDays,
		DefaultApplyMode:          c.DefaultApplyMode,
		DefaultAutoApplyMinScore:  c.DefaultAutoApplyMinScore,
		DefaultMinMatchScore:      c.DefaultMinMatchScore,
		DefaultWeights: searchprofile.Weights{
			Role: c.DefaultWeightRole, MustHave: c.DefaultWeightMustHave,
			NiceToHave: c.DefaultWeightNiceToHave, Similarity: c.DefaultWeightSimilarity,
		},
		MaxSearchProfiles: c.MaxSearchProfiles,
		MaxListItems:      c.MaxListItems,
		MaxFreshnessDays:  c.MaxFreshnessDays,
	}
}

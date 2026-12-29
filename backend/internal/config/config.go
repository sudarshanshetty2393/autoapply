package config

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/envenum"
)

type Config struct {
	ServiceName           string      `default:"JOBSTRIDE"`
	Env                   envenum.Env `default:"local"`
	ServerAddress         string      `default:"localhost"`
	ServerPort            string      `default:"8080"`
	ServerShutdownTimeout int         `default:"15"`
	ServerTrustedProxies  string      `default:""` // comma separated IPs/CIDRs of a reverse proxy in front (Caddy); empty = none
	Timezone              string      `default:"Asia/Kolkata"`
	DB                    DBConfig
	Log                   LogConfig
	Google                GoogleConfig
	Auth                  AuthConfig
	Crypto                CryptoConfig
	Storage               StorageConfig
	Backup                BackupConfig
	Resume                ResumeConfig
	Worker                WorkerConfig
	Search                SearchConfig
	Controls              ControlsConfig
	Crawl                 CrawlConfig
	LLM                   LLMConfig
	Match                 MatchConfig
	Browser               BrowserConfig
	Apply                 ApplyConfig
	Telegram              TelegramConfig
	Notify                NotifyConfig
	History               HistoryConfig
	Extension             ExtensionConfig
	RateLimit             RateLimitConfig
	Sentry                SentryConfig
	Cleanup               CleanupConfig
	Dashboard             DashboardConfig
	Discover              DiscoverConfig
	Referral              ReferralConfig
	Writer                WriterConfig
	Plan                  PlanConfig
	Cashfree              CashfreeConfig
	Payment               PaymentConfig
	Site                  SiteConfig
}

// CashfreeConfig is the payment provider's account.
type CashfreeConfig struct {
	AppID          string `default:""`
	SecretKey      string `default:""`
	Env            string `default:"sandbox"` // sandbox (test keys, no real money) or production
	APIVersion     string `default:"2025-01-01"`
	TimeoutSeconds int    `default:"20"`
}

// PaymentConfig is what is sold. With Cashfree's test keys on a server that isn't local, only admins can buy.
type PaymentConfig struct {
	Enabled       bool `default:"false"`
	PricePro      int  `default:"499"` // rupees
	PriceProPlus  int  `default:"899"`
	PricePack     int  `default:"99"`
	PlanDays      int  `default:"30"`
	PackTailoring int  `default:"10"`
	PackReferrals int  `default:"5"`
	OrderMinutes  int  `default:"30"` // how long the user has to pay
	SettleMinutes int  `default:"10"` // how often payments whose result never came are asked for
	MaxPerHour    int  `default:"10"` // payments one user can start in an hour
	RemindDays    int  `default:"3"`  // days before a plan ends its user is told, and again on the last day
}

type DBConfig struct {
	DBHost           string `default:"localhost"`
	DBPort           string `default:"5432"`
	DBUser           string `default:""`
	DBPassword       string `default:""`
	DBName           string `default:"autoapply"`
	DBSSLMode        string `default:"disable"`
	DBMaxOpenConns   int    `default:"10"`
	DBMaxIdleConns   int    `default:"5"`
	DBMaxConnMinute  int    `default:"60"`
	DBMaxIdleSeconds int    `default:"60"`   // idle connections close after this, so the database can sleep
	DBLogLevel       string `default:"warn"` // silent | error | warn | info (info logs every SQL query)
	DBSlowQueryMs    int    `default:"500"`
}

type GoogleConfig struct {
	ClientId     string `default:""`
	ClientSecret string `default:""`
	RedirectURL  string `default:"http://localhost:8080/api/v1/auth/callback"`
	// IssuerURL is Google's. Only ENV=local may point it elsewhere (the end-to-end tests' stand-in Google).
	IssuerURL string `default:"https://accounts.google.com"`
}

type AuthConfig struct {
	SessionTTLHours int    `default:"720"`
	CookieSecure    bool   `default:"true"`
	WebBaseURL      string `default:"http://localhost:5173"` // the web app; logins end here
	AdminEmails     string `default:""`                      // comma separated; these Google accounts always sign in as ADMIN
}

// CryptoConfig holds AES-256 keys as "version:base64key" pairs, comma separated,
// e.g. "1:abc...,2:def...". New data is encrypted with ActiveKeyVersion.
type CryptoConfig struct {
	Keys             string `default:""`
	ActiveKeyVersion int    `default:"1"`
}

// StorageConfig is S3-compatible object storage (Backblaze B2). Uploads return 503 until it is filled in.
type StorageConfig struct {
	Endpoint        string `default:""` // e.g. https://s3.us-west-004.backblazeb2.com
	Region          string `default:""` // empty: read from a B2 endpoint (us-west-004), else us-east-1
	AccessKeyId     string `default:""` // B2 keyID
	SecretAccessKey string `default:""` // B2 applicationKey
	Bucket          string `default:"autoapply"`
	TimeoutSeconds  int    `default:"30"`
}

// BackupConfig: nightly database dumps kept in the file storage (deploy/backup.sh runs "backup save").
type BackupConfig struct {
	Prefix         string `default:"backups/db/"` // key prefix in the bucket; <prefix>latest names the newest dump
	MaxMB          int    `default:"2048"`        // a dump bigger than this is refused (it is held in memory to upload)
	TimeoutSeconds int    `default:"900"`         // one upload or download, much longer than a resume's
}

type ResumeConfig struct {
	MaxFileSizeMB         int    `default:"2"`
	LockHours             int    `default:"24"`
	MaxNameLength         int    `default:"60"`
	MaxRoleTags           int    `default:"10"`
	MaxSkills             int    `default:"50"`
	MaxSkillYears         int    `default:"100"`
	MaxAnswerLength       int    `default:"5000"`
	ExtractTimeoutSeconds int    `default:"30"`
	ExtractMaxAttempts    int    `default:"3"`
	PdftotextPath         string `default:"pdftotext"`
	DescribeMinutes       int    `default:"60"` // how often resumes not yet read by the AI are read (catch-up after failures)
	DescribeBatch         int    `default:"10"` // resumes read per run
	// ATS check: keywords come from the skills the user's matches of the last AtsDemandDays ask for; with fewer than
	// AtsMinMatches matches, from the newest AtsCategorySample open jobs of their search's kinds of work
	AtsDemandDays     int     `default:"30"`
	AtsMinMatches     int     `default:"10"`
	AtsCategorySample int     `default:"300"`
	AtsKeywords       int     `default:"15"`  // skills listed at most
	AtsMinSkillShare  float64 `default:"0.1"` // a skill asked by fewer of those jobs is left out
	AtsMaxTries       int     `default:"3"`   // AI readings of a resume's sections tried before the catch-up gives up
	AtsRecheckSeconds int     `default:"30"`  // "Check again" within this time returns the last report
	// the shown score tops out at AtsMaxScore (no check is certain); verdicts on the shown score: strong from
	// AtsStrongFrom, almost there from AtsAlmostFrom
	AtsMaxScore            int `default:"86"`
	AtsStrongFrom          int `default:"75"`
	AtsAlmostFrom          int `default:"60"`
	BuilderMaxBodyKB       int `default:"256"` // largest builder preview or save request
	TailorPrintMaxAttempts int `default:"3"`   // tries at printing an approved tailored resume
}

// WorkerConfig tunes the River job worker (the "worker" command).
type WorkerConfig struct {
	MaxWorkers          int `default:"10"`
	UserWorkers         int `default:"3"` // the "user" queue: resume reading and re-matching people wait on
	FetchPollSeconds    int `default:"5"`
	ShutdownSeconds     int `default:"30"`
	JobTimeoutSeconds   int `default:"300"`
	CompletedJobsKeepHr int `default:"6"`
	PgxMaxConns         int `default:"5"`
	// BurstMinutes: the worker works in bursts this far apart and closes its database connections in between, so a
	// database billed by awake time (Neon) can sleep; 0 keeps it running all the time
	BurstMinutes int `default:"30"`
	// IdleSeconds: a burst ends once nothing has been due for this long
	IdleSeconds int `default:"60"`
	// StayAwakeMinutes: a burst doesn't end while a job is due this soon (bot applications spaced minutes apart)
	StayAwakeMinutes int `default:"5"`
	// WakeListen: the worker's address for wake-up calls (people's own actions start a burst at once)
	WakeListen string `default:":8081"`
	// WakeURL: where the appserver sends wake-up calls after queueing work; "" sends none
	WakeURL string `default:""`
	// WakeToken: shared secret for wake-up calls; "" accepts them from the private network without one
	WakeToken string `default:""`
}

// SearchConfig: defaults for a new search profile (users can change theirs) and limits.
type SearchConfig struct {
	DefaultName               string  `default:"My search"`
	DefaultJobCategories      string  `default:"BACKEND,FULL_STACK"`
	DefaultTargetRoles        string  `default:""` // extra titles to include; the job categories already cover their titles
	DefaultExcludedTitleWords string  `default:""` // seniority comes from the experience band, not skip words
	DefaultMinCtcLpa          float64 `default:"0"`
	DefaultUnknownSalaryRule  string  `default:"REVIEW"`
	DefaultExperienceBand     string  `default:"FRESHER"`            // FRESHER, JUNIOR, MID or SENIOR; sets the years range
	DefaultPlaces             string  `default:"INDIA,REMOTE_INDIA"` // INDIA, CITY:<key>, REMOTE_INDIA, COUNTRY:<code>
	DefaultWorkModes          string  `default:"ONSITE,HYBRID,REMOTE"`
	DefaultFreshnessDays      int     `default:"7"`
	DefaultApplyMode          string  `default:"REVIEW_FIRST"`
	DefaultAutoApplyMinScore  int     `default:"80"`
	DefaultMinMatchScore      int     `default:"60"`
	DefaultWeightRole         int     `default:"30"`
	DefaultWeightMustHave     int     `default:"40"`
	DefaultWeightNiceToHave   int     `default:"15"`
	DefaultWeightSimilarity   int     `default:"15"`
	MaxListItems              int     `default:"50"`
	MaxFreshnessDays          int     `default:"90"`
}

// ControlsConfig: defaults for a user's master controls, and hard caps users can't exceed.
type ControlsConfig struct {
	DefaultDryRun                 bool   `default:"true"`
	DefaultDailyLimit             int    `default:"20"`
	DefaultPerCompanyMonthlyLimit int    `default:"5"`
	DefaultMaxPerHour             int    `default:"6"`
	DefaultActiveHoursStart       string `default:"09:00"`
	DefaultActiveHoursEnd         string `default:"21:00"`
	MaxDailyLimit                 int    `default:"50"`
	MaxPerHourLimit               int    `default:"15"`
	MaxPerCompanyMonthlyLimit     int    `default:"20"`
}

// CrawlConfig controls fetching company job boards (shared by all users).
type CrawlConfig struct {
	IntervalHours         int     `default:"6"`
	SchedulerMinutes      int     `default:"60"`
	HTTPTimeoutSeconds    int     `default:"20"`
	DetectTimeoutSeconds  int     `default:"10"`
	UserAgent             string  `default:"JobStrideBot/1.0 (+https://jobstride.in/bot; job search assistant; respects robots.txt)"`
	HostRatePerSecond     float64 `default:"1"`
	HostBurst             int     `default:"2"`
	MaxBodyMB             int     `default:"20"`
	MaxJobsPerCompany     int     `default:"3000"`
	MaxAttempts           int     `default:"3"`
	DueBatchSize          int     `default:"500"`
	RespectRobots         bool    `default:"true"`
	SeedFile              string  `default:"seed/companies.csv"`
	ApplyModeRecheckHours int     `default:"24"`    // how often MANUAL companies are checked for a new form handler
	MaxDetailsPerCrawl    int     `default:"100"`   // job pages read per crawl on boards whose lists have no descriptions (Workday)
	OwnSiteCountry        string  `default:"India"` // own-site boards (Amazon, Eightfold, Oracle) read only this country's jobs; "" = all
	BusyRetries           int     `default:"3"`     // a site answering 429/503 is asked again this many times…
	BusyWaitSeconds       int     `default:"30"`    // …after its Retry-After, or this long when it gives none…
	BusyMaxWaitSeconds    int     `default:"120"`   // …but never longer than this
	BusyMinRatePerSecond  float64 `default:"0.1"`   // busy answers never slow a site below this rate…
	BusyRecoverMinutes    int     `default:"60"`    // …and it is back to normal after this long without one
	DetailReserveSeconds  int     `default:"60"`    // a crawl stops reading job pages this long before its timeout, to save them
	JobTimeoutSeconds     int     `default:"900"`   // a crawl job may run this long (Workday reads many pages, one per second)
	// Sites under these domains share one pace (Workday limits requests per visitor across all its companies)
	SharedPaceDomains     string  `default:"myworkdayjobs.com,myworkdaysite.com"`
	SharedRatePerSecond   float64 `default:"0.5"` // requests per second for all of a shared domain's sites together
	WorkdayMaxPages       int     `default:"25"`  // list pages (20 jobs each, newest first) a Workday crawl reads
	FactsMinutes          int     `default:"60"`  // how often stored jobs without facts (kind, level, cities, skills) are read
	FactsBatch            int     `default:"500"` // jobs read per query
	BlockedRecheckDays    int     `default:"14"`  // a site that turns crawlers away is tried again after this long
	FailedMaxHours        int     `default:"72"`  // a company whose checks keep failing is checked less often, down to this
	UnseenKeepDays        int     `default:"14"`  // a job missing from a list read only in part is closed after this long
	WorkdayMaxDetails     int     `default:"60"`  // job pages a Workday crawl reads; the rest come on later crawls
	WorkdayIntervalHours  int     `default:"12"`  // Workday companies are crawled this often…
	WorkdaySpacingMinutes int     `default:"4"`   // …and start this many minutes apart
}

// LLMConfig: providers for JD analysis, embeddings and form-label mapping. Without any
// key the built-in keyword analyzer is used and similarity scoring is skipped.
type LLMConfig struct {
	AnalyzeProviders       string  `default:"deepseek,gemini,groq,groqfallback,claude"` // tried in this order
	MapFieldProviders      string  `default:"claude,deepseek,gemini,groq,groqfallback"`
	RequestTimeoutSeconds  int     `default:"60"`
	MaxJdChars             int     `default:"12000"`
	MaxResumeChars         int     `default:"12000"` // resume text sent when the AI reads a resume (contact details removed)
	MaxRetries             int     `default:"2"`
	Workers                int     `default:"6"` // parallel AI reads (River "llm" queue); they mostly wait for the AI, so they cost little CPU
	AnalyzeMaxAttempts     int     `default:"5"`
	RateLimitSnoozeSec     int     `default:"60"`
	MaxCooldownMinutes     int     `default:"60"` // a provider that says "try again in …" is skipped that long, at most this
	TimeoutCooldownMinutes int     `default:"10"` // a provider that didn't answer within the request timeout is skipped this long
	Temperature            float64 `default:"0"`

	GeminiAPIKey         string `default:""`
	GeminiBaseURL        string `default:"https://generativelanguage.googleapis.com/v1beta"`
	GeminiModel          string `default:"gemini-3.8-flash"`
	GeminiEmbeddingModel string `default:"gemini-embedding-001"`
	GeminiRPM            int    `default:"10"`
	EmbeddingDimensions  int    `default:"768"`

	GroqAPIKey  string `default:""`
	GroqBaseURL string `default:"https://api.groq.com/openai/v1"`
	GroqModel   string `default:"openai/gpt-oss-120b"`
	GroqRPM     int    `default:"30"`
	// more Groq models, each with its own daily token limit, same key; "groqfallback" in the provider lists
	// stands for all of them, tried in this order
	GroqFallbackModels string `default:"llama-3.3-70b-versatile,llama-3.1-8b-instant"`
	GroqFallbackRPM    int    `default:"30"`

	// DeepSeek's OpenAI-compatible API ("deepseek" in the provider lists)
	DeepSeekAPIKey  string `default:""`
	DeepSeekBaseURL string `default:"https://api.deepseek.com"`
	DeepSeekModel   string `default:"deepseek-chat"`
	DeepSeekRPM     int    `default:"60"`

	AnthropicAPIKey string `default:""`
	AnthropicModel  string `default:"claude-haiku-5-5"`
	AnthropicRPM    int    `default:"50"`
}

// MatchConfig tunes filtering and resume scoring.
type MatchConfig struct {
	TieMarginPoints     float64 `default:"5"`
	SimilarityFloor     float64 `default:"0.4"`
	CompanyCooldownDays int     `default:"30"`
	MaxAttempts         int     `default:"3"`
	JobsPerBatch        int     `default:"50"`
	RematchLookbackDays int     `default:"30"`
	RematchDebounceSec  int     `default:"5"` // settings changes within this window share one rematch
	UsdToInr            float64 `default:"85"`
	MaxSuggestedSkills  int     `default:"25"`
	TitleSkipSamples    int     `default:"50"` // title skips are counted; the newest this many per user are kept to show as examples
	SalaryBandsFile     string  `default:"seed/salary_bands.csv"`
	FocusPoints         float64 `default:"15"` // most points a resume's focus (role, main stack) adds when picking a resume
	ResumePickMargin    float64 `default:"10"` // resumes this close are a close call: the AI picks among them
	ResumePickMax       int     `default:"4"`  // at most this many resumes are offered to the AI
	// the AI reads the resume and the job together for matches that pass every filter (how many: PLAN_AIREVIEWS),
	// weighted FitWeight in the match's score
	FitWeight       float64 `default:"0.5"`
	FitMaxAttempts  int     `default:"3"`
	FirstReviews    int     `default:"10"` // each user's best matches are reviewed ahead of everyone's other reviews
	ReviewDelaySecs int     `default:"60"` // new matches are gathered this long, so the best are reviewed first
}

// BrowserConfig sizes the headless Chrome pool used to fill application forms.
type BrowserConfig struct {
	MaxPages             int    `default:"2"` // pages open at once; each needs ~150-300 MB RAM
	Headless             bool   `default:"true"`
	BinPath              string `default:""`      // empty: installed Chrome if found, else go-rod downloads Chromium
	NoSandbox            bool   `default:"false"` // true inside Docker
	PageTimeoutSeconds   int    `default:"90"`    // loading the form page
	ActionTimeoutSeconds int    `default:"20"`    // each click, fill, dropdown or screenshot
	SettleMs             int    `default:"2500"`  // wait after load for script-built forms
	OptionWaitMs         int    `default:"700"`   // wait for dropdown options after typing
	ViewportWidth        int    `default:"1280"`
	ViewportHeight       int    `default:"900"`
	ScreenshotQuality    int    `default:"70"`  // JPEG quality 1-100
	MaxOptions           int    `default:"200"` // options read per dropdown
}

// ApplyConfig drives the apply engine. SubmitEnabled is the server-wide submit lock:
// while false no form is ever submitted, whatever a user's dry-run setting says.
//
// BotEnabled is the bot itself. While false nothing opens or fills a form for a user: every approved match goes
// to the Apply by hand list, automatic apply modes wait for the user, and the web app hides everything of the bot's.
type ApplyConfig struct {
	BotEnabled           bool    `default:"false"`
	SubmitEnabled        bool    `default:"false"`
	SchedulerMinutes     int     `default:"5"`
	MinGapSeconds        int     `default:"60"`
	MaxGapSeconds        int     `default:"180"`
	MaxAttempts          int     `default:"3"`
	JobTimeoutSeconds    int     `default:"300"`
	StaleAttemptMinutes  int     `default:"20"`
	CompanyLimitDays     int     `default:"30"`
	AnswerMatchThreshold float64 `default:"0.75"` // word overlap needed to reuse a saved answer for a new label
	MaxQuestionLength    int     `default:"500"`
	MaxListItems         int     `default:"100"`
	UnsupportedPerTick   int     `default:"20"`  // matches on unsupported ATS parked per scheduling pass
	ManualParkPerTick    int     `default:"200"` // queued by-hand matches (all users, switch on or off) listed per pass
	BlocksBeforeManual   int     `default:"3"`   // login walls or CAPTCHAs in a row before a company switches to MANUAL
	ManualArchiveDays    int     `default:"14"`  // Manual apply items still pending after this many days are archived
	ManualSnoozeDays     int     `default:"1"`   // a snoozed item comes back after this many days, at the start of active hours
	SubmitWaitSeconds    int     `default:"30"`  // after Submit, how long to watch for a confirmation or an error
	LiveFailureStop      int     `default:"3"`   // refused or unsure submissions in a row before live applying pauses itself
}

// TelegramConfig is the bot that sends alerts. Empty BotToken turns Telegram off.
type TelegramConfig struct {
	BotToken           string `default:""`
	BotUsername        string `default:""` // without @, used for the t.me link
	APIBaseURL         string `default:"https://api.telegram.org"`
	PollTimeoutSeconds int    `default:"30"` // long poll; the HTTP timeout is this plus HTTPTimeoutSeconds
	HTTPTimeoutSeconds int    `default:"15"`
	LinkCodeTTLMinutes int    `default:"10"`
	SendMaxAttempts    int    `default:"5"`
}

// NotifyConfig holds defaults for new users' alert settings and the daily summary check.
type NotifyConfig struct {
	DefaultDailySummary bool `default:"true"`
	DefaultSummaryHour  int  `default:"21"` // user's local time
	DefaultOnApplied    bool `default:"false"`
	DefaultOnQueue      bool `default:"true"`
	DefaultOnFailure    bool `default:"true"`
	DefaultOnFollowed   bool `default:"true"`
	FollowedMinutes     int  `default:"60"` // how often new jobs at followed companies are looked for
	FollowedMinFit      int  `default:"45"` // the lowest fit worth an alert
	FollowedJobs        int  `default:"5"`  // jobs named in one alert; the rest are counted
	SummaryCheckMinutes int  `default:"15"`
	SummaryManualItems  int  `default:"5"` // top pending Manual apply items listed in the daily summary
}

type HistoryConfig struct {
	MaxExportRows int `default:"5000"`
	StatsDays     int `default:"30"`
	MaxNoteLength int `default:"500"`
}

type ExtensionConfig struct {
	TokenTTLDays  int `default:"180"`
	MaxTokens     int `default:"5"`
	MaxNameLength int `default:"60"`
	MaxNewAnswers int `default:"50"`
	// AnswerSeconds caps how long one step's answers may take; questions the AI hasn't matched by then need the user
	AnswerSeconds int `default:"20"`
}

// RateLimitConfig limits requests per client IP (all routes) and per logged-in user.
type RateLimitConfig struct {
	Enabled          bool `default:"true"`
	PerIPPerMinute   int  `default:"300"`
	PerUserPerMinute int  `default:"600"`
	Burst            int  `default:"60"`
	IdleMinutes      int  `default:"10"` // forget a client after this long without requests
}

// SentryConfig reports errors and panics to Sentry. Empty DSN turns it off.
type SentryConfig struct {
	DSN              string  `default:""`
	Environment      string  `default:""` // empty: ENV
	TracesSampleRate float64 `default:"0"`
	FlushSeconds     int     `default:"2"`
}

// CleanupConfig drives the daily cleanup job.
type CleanupConfig struct {
	IntervalHours        int `default:"24"`
	SessionKeepDays      int `default:"7"` // expired or revoked sessions are deleted after this
	NotificationKeepDays int `default:"90"`
	TokenKeepDays        int `default:"30"`    // expired or revoked extension tokens
	ClosedJobKeepDays    int `default:"3"`     // closed jobs nothing points to are deleted after this
	JobDeleteBatch       int `default:"1000"`  // closed jobs deleted per statement, so the table is never locked long
	SkipKeepDays         int `default:"7"`     // skip records not updated for this long are deleted
	SkipCountKeepDays    int `default:"30"`    // daily counts of title skips are kept this long
	TrimBatch            int `default:"10000"` // job texts stored before filler stripping are stripped this many per run
	UsageKeepDays        int `default:"365"`   // credits spent (and so which jobs were opened) are kept this long
	TailoredKeepDays     int `default:"7"`     // tailored resumes of rejected, stopped or expired matches go after this
	TailoredBatch        int `default:"200"`   // tailored resumes deleted per cleanup run
	ExpiredMatchKeepDays int `default:"14"`    // matches of closed jobs the user never acted on are deleted after this
}

// SiteConfig is about the public job pages (/job-openings) that search engines read.
type SiteConfig struct {
	RefreshMinutes int    `default:"60"`    // how often the pages are worked out again
	JobsShown      int    `default:"10"`    // openings a page shows without signing in
	MinJobs        int    `default:"10"`    // pages with fewer jobs are kept out of search engines
	MinComboJobs   int    `default:"20"`    // … for a kind of work or a skill in one city
	MinCompanyJobs int    `default:"5"`     // … for a company
	TopSkills      int    `default:"5"`     // a job is listed under the skills it mentions most
	SignupOpen     bool   `default:"false"` // what the pages say: anyone can sign in, or by invite
	SupportEmail   string `default:"support@jobstride.in"`
}

// DiscoverConfig tunes Find jobs.
type DiscoverConfig struct {
	DefaultDays  int `default:"30"`    // posted within this many days unless the user picks another
	SeenDays     int `default:"14"`    // jobs their board hasn't shown for this long are left out
	PageSize     int `default:"20"`    // jobs per page
	MaxTextChars int `default:"20000"` // longest pasted job description that is read
}

// ReferralConfig is about finding people to ask for a referral (how many jobs: PLAN_REFERRALS).
type ReferralConfig struct {
	ShowPeople        int    `default:"4"`
	MinPeople         int    `default:"2"`   // fewer found: no credit is used
	KeepDays          int    `default:"14"`  // people found at a company are reused this long, then deleted
	RetryHours        int    `default:"24"`  // … after a search that found too few
	SearchesPerAsk    int    `default:"2"`   // web searches the AI may make for one company
	MaxSearchesPerDay int    `default:"200"` // companies searched in a day, over all users
	Rewrites          int    `default:"3"`   // times the AI writes the texts of one job again
	HiddenProfiles    string // comma-separated ends of LinkedIn addresses (linkedin.com/in/<this>) never shown
}

// WriterConfig limits the resume writer (how many resumes and AI rewords: PLAN_WRITTENRESUMES, PLAN_REWORDING).
type WriterConfig struct {
	MaxSourceKB      int `default:"64"`    // longest source of one
	MaxTargetChars   int `default:"20000"` // longest pasted job description to score against
	DemandMinutes    int `default:"10"`    // how long the skills a user's jobs ask for are reused between previews
	PrintMaxAttempts int `default:"3"`
}

type DashboardConfig struct {
	ChartDays int `default:"14"` // days in the applications chart
	ListItems int `default:"5"`  // items in each dashboard list
}

type LogConfig struct {
	Level    string `default:"debug"`
	Encoding string `default:"json"`
}

func (c *Config) IsLocal() bool {
	return c.Env == envenum.LOCAL
}

// GoogleIssuerURL is Google's sign-in server; a stand-in is honoured only on local (end-to-end tests).
func (c *Config) GoogleIssuerURL() string {
	if c.IsLocal() && c.Google.IssuerURL != "" {
		return c.Google.IssuerURL
	}

	return GoogleIssuer
}

// GoogleIssuer is Google's OpenID issuer.
const GoogleIssuer = "https://accounts.google.com"

var c *Config

func NewConfig() (*Config, error) {
	if c != nil {
		return c, nil
	}

	defaultConfig := &Config{}

	loadedConfig, err := LoadConfig(defaultConfig)
	if err != nil {
		return nil, err
	}

	c = loadedConfig

	return c, nil
}

// PlanConfig is what each plan gives, as "Free,Pro,Pro+": -1 is no limit, 0 is not in the plan.
type PlanConfig struct {
	// credits, refilled each period
	JobViews   string `default:"50,-1,-1"` // jobs opened in Find jobs
	MatchViews string `default:"10,-1,-1"` // matches opened
	Tailoring  string `default:"3,30,85"`  // jobs a resume is tailored for
	Messages   string `default:"0,10,30"`  // jobs cover letters and answers are written for
	Referrals  string `default:"0,11,25"`  // jobs people to ask are found for
	AiReviews  string `default:"20,150,300"`
	JobChecks  string `default:"3,-1,-1"` // pasted jobs
	Rewording  string `default:"0,30,60"`
	// how many at once
	Resumes        string `default:"1,5,5"`
	WrittenResumes string `default:"1,5,5"`
	Searches       string `default:"1,3,5"`
	Follows        string `default:"0,25,-1"`
	// in the plan (1) or not (0)
	Extension    string `default:"0,1,1"`
	JobReview    string `default:"0,1,1"`
	SkippedJobs  string `default:"0,1,1"`
	AlertDetails string `default:"0,1,1"`
	TexFile      string `default:"0,1,1"`
	JobCompare   string `default:"0,0,1"`
	AddCompany   string `default:"0,1,1"`

	TailorTries    int `default:"2"`   // tailorings of one job on one credit
	MessageTries   int `default:"3"`   // letters and answers about one job on one credit
	JobViewsPerDay int `default:"300"` // jobs anyone but an admin can open in a day (0: any number)
	PeriodDays     int `default:"30"`  // how often a paid plan's credits refill (Free: with the calendar month)
	MaxDays        int `default:"366"` // longest an admin gives a plan for
}

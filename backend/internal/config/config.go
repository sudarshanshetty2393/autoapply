package config

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/envenum"
)

type Config struct {
	ServiceName           string      `default:"AUTOAPPLY"`
	Env                   envenum.Env `default:"local"`
	ServerAddress         string      `default:"localhost"`
	ServerPort            string      `default:"8080"`
	ServerShutdownTimeout int         `default:"15"`
	Timezone              string      `default:"Asia/Kolkata"`
	DB                    DBConfig
	Log                   LogConfig
	Google                GoogleConfig
	Auth                  AuthConfig
	Crypto                CryptoConfig
	Storage               StorageConfig
	Resume                ResumeConfig
	Worker                WorkerConfig
}

type DBConfig struct {
	DBHost          string `default:"localhost"`
	DBPort          string `default:"5432"`
	DBUser          string `default:""`
	DBPassword      string `default:""`
	DBName          string `default:"autoapply"`
	DBSSLMode       string `default:"disable"`
	DBMaxOpenConns  int    `default:"10"`
	DBMaxIdleConns  int    `default:"5"`
	DBMaxConnMinute int    `default:"60"`
	DBLogLevel      string `default:"warn"` // silent | error | warn | info (info logs every SQL query)
	DBSlowQueryMs   int    `default:"500"`
}

type GoogleConfig struct {
	ClientId     string `default:""`
	ClientSecret string `default:""`
	RedirectURL  string `default:"http://localhost:8080/api/v1/auth/callback"`
}

type AuthConfig struct {
	SessionTTLHours      int    `default:"720"`
	CookieSecure         bool   `default:"true"`
	PostLoginRedirectURL string `default:"/api/v1/auth/me"`
	BootstrapAdminEmail  string `default:""`
	DevLogin             bool   `default:"false"`
}

// CryptoConfig holds AES-256 keys as "version:base64key" pairs, comma separated,
// e.g. "1:abc...,2:def...". New data is encrypted with ActiveKeyVersion.
type CryptoConfig struct {
	Keys             string `default:""`
	ActiveKeyVersion int    `default:"1"`
}

// StorageConfig is Cloudflare R2 (S3-compatible). Uploads return 503 until it is filled in.
type StorageConfig struct {
	R2AccountId       string `default:""`
	R2AccessKeyId     string `default:""`
	R2SecretAccessKey string `default:""`
	R2Bucket          string `default:"autoapply"`
	R2Endpoint        string `default:""` // optional override; default https://<account>.r2.cloudflarestorage.com
	TimeoutSeconds    int    `default:"30"`
}

type ResumeConfig struct {
	MaxResumes            int    `default:"5"`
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
}

// WorkerConfig tunes the River job worker (the "worker" command).
type WorkerConfig struct {
	MaxWorkers          int `default:"10"`
	FetchPollSeconds    int `default:"5"`
	ShutdownSeconds     int `default:"30"`
	JobTimeoutSeconds   int `default:"300"`
	CompletedJobsKeepHr int `default:"72"`
	PgxMaxConns         int `default:"5"`
}

type LogConfig struct {
	Level    string `default:"debug"`
	Encoding string `default:"json"`
}

func (c *Config) IsLocal() bool {
	return c.Env == envenum.LOCAL
}

// IsDevLoginEnabled is true only on local with AUTH_DEVLOGIN=true, never on a server.
func (c *Config) IsDevLoginEnabled() bool {
	return c.IsLocal() && c.Auth.DevLogin
}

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

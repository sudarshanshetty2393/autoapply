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
	DB                    DBConfig
	Log                   LogConfig
	Google                GoogleConfig
	Auth                  AuthConfig
	Crypto                CryptoConfig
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

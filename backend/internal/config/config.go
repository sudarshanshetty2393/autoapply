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

type LogConfig struct {
	Level    string `default:"debug"`
	Encoding string `default:"json"`
}

func (c *Config) IsLocal() bool {
	return c.Env == envenum.LOCAL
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

package config

import (
	"testing"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/enum/envenum"
)

func TestLoadConfigDefaults(t *testing.T) {
	cfg, err := LoadConfig(&Config{})
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.ServerPort != "8080" {
		t.Errorf("server port = %q, want 8080", cfg.ServerPort)
	}

	if cfg.DB.DBName != "autoapply" {
		t.Errorf("db name = %q, want autoapply", cfg.DB.DBName)
	}

	if cfg.DB.DBMaxOpenConns != 10 {
		t.Errorf("db max open conns = %d, want 10", cfg.DB.DBMaxOpenConns)
	}

	if cfg.Env != envenum.LOCAL || !cfg.IsLocal() {
		t.Errorf("env = %q, want local", cfg.Env)
	}
}

func TestLoadConfigEnvOverride(t *testing.T) {
	t.Setenv("SERVERPORT", "9090")
	t.Setenv("DB_DBHOST", "db.internal")
	t.Setenv("DB_DBNAME", "autoapply_test")
	t.Setenv("DB_DBMAXOPENCONNS", "25")
	t.Setenv("LOG_LEVEL", "info")
	t.Setenv("ENV", "prod")

	cfg, err := LoadConfig(&Config{})
	if err != nil {
		t.Fatalf("load config: %v", err)
	}

	if cfg.ServerPort != "9090" {
		t.Errorf("server port = %q, want 9090", cfg.ServerPort)
	}

	if cfg.DB.DBHost != "db.internal" {
		t.Errorf("db host = %q, want db.internal", cfg.DB.DBHost)
	}

	if cfg.DB.DBName != "autoapply_test" {
		t.Errorf("db name = %q, want autoapply_test", cfg.DB.DBName)
	}

	if cfg.DB.DBMaxOpenConns != 25 {
		t.Errorf("db max open conns = %d, want 25", cfg.DB.DBMaxOpenConns)
	}

	if cfg.Log.Level != "info" {
		t.Errorf("log level = %q, want info", cfg.Log.Level)
	}

	if cfg.Env != envenum.PROD || cfg.IsLocal() {
		t.Errorf("env = %q, want prod", cfg.Env)
	}
}

func TestGoogleStandInOnlyOnLocal(t *testing.T) {
	c := &Config{Env: envenum.LOCAL, Google: GoogleConfig{IssuerURL: "http://localhost:9100"}}
	if got := c.GoogleIssuerURL(); got != "http://localhost:9100" {
		t.Errorf("local issuer = %q", got)
	}

	for _, env := range []envenum.Env{envenum.DEV, envenum.PROD} {
		c.Env = env
		if got := c.GoogleIssuerURL(); got != GoogleIssuer {
			t.Errorf("%s issuer = %q, want Google's", env, got)
		}
	}
}

package internal

import (
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
)

// InfraServices holds outside clients and config values that services need.
// Clients (Google OAuth, R2, LLM, Telegram, ...) are added here as each step lands.
type InfraServices struct {
	ServiceName string
}

func NewInfraServices(c *config.Config) InfraServices {
	return InfraServices{
		ServiceName: c.ServiceName,
	}
}

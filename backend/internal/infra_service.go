package internal

import (
	"fmt"
	"time"

	"github.com/sudarshanshetty2393/autoapply/backend/internal/application/auth"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/config"
	"github.com/sudarshanshetty2393/autoapply/backend/internal/infrastructure/client/google"
	"github.com/sudarshanshetty2393/autoapply/backend/pkg/crypto"
)

// InfraServices holds outside clients and config values that services need.
type InfraServices struct {
	ServiceName  string
	GoogleClient google.GoogleClient
	Cipher       *crypto.Cipher
	AuthSettings auth.Settings
}

func NewInfraServices(c *config.Config) (InfraServices, error) {
	cipher, err := crypto.NewCipher(c.Crypto.Keys, c.Crypto.ActiveKeyVersion)
	if err != nil {
		return InfraServices{}, fmt.Errorf("%w (set CRYPTO_KEYS; generate a key with: go run cmd/main.go crypto genkey)", err)
	}

	// EncryptedString columns use this cipher
	crypto.SetDefaultCipher(cipher)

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
	}, nil
}

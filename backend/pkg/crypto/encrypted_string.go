package crypto

import (
	"database/sql/driver"
	"errors"
	"fmt"
	"sync"
)

var (
	defaultCipher *Cipher
	defaultMu     sync.RWMutex
)

// SetDefaultCipher sets the cipher used by EncryptedString; call once at startup.
func SetDefaultCipher(c *Cipher) {
	defaultMu.Lock()
	defer defaultMu.Unlock()

	defaultCipher = c
}

func getDefaultCipher() (*Cipher, error) {
	defaultMu.RLock()
	defer defaultMu.RUnlock()

	if defaultCipher == nil {
		return nil, errors.New("crypto: default cipher is not set")
	}

	return defaultCipher, nil
}

// EncryptedString is a string column stored encrypted at rest. Use it on entity
// fields holding personal data: the database only ever sees ciphertext.
type EncryptedString string

func (e EncryptedString) Value() (driver.Value, error) {
	c, err := getDefaultCipher()
	if err != nil {
		return nil, err
	}

	return c.EncryptString(string(e))
}

func (e *EncryptedString) Scan(value interface{}) error {
	if value == nil {
		*e = ""
		return nil
	}

	var stored string

	switch v := value.(type) {
	case string:
		stored = v
	case []byte:
		stored = string(v)
	default:
		return fmt.Errorf("crypto: cannot scan %T into EncryptedString", value)
	}

	c, err := getDefaultCipher()
	if err != nil {
		return err
	}

	plaintext, err := c.DecryptString(stored)
	if err != nil {
		return err
	}

	*e = EncryptedString(plaintext)

	return nil
}

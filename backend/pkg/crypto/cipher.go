package crypto

import (
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strconv"
	"strings"
)

const (
	keySize       = 32 // AES-256
	versionPrefix = "v"
)

var (
	ErrNoKeys          = errors.New("crypto: no keys configured")
	ErrUnknownVersion  = errors.New("crypto: unknown key version")
	ErrMalformedCipher = errors.New("crypto: malformed ciphertext")
)

// Cipher encrypts with AES-256-GCM. Every ciphertext is prefixed with the key
// version ("v1:<base64>") so keys can be rotated: new data uses the active key,
// old data still decrypts with the key it was written with.
type Cipher struct {
	aeads         map[int]cipher.AEAD
	activeVersion int
}

// NewCipher parses keys in the form "1:<base64 32 bytes>,2:<base64 32 bytes>".
func NewCipher(keys string, activeVersion int) (*Cipher, error) {
	if strings.TrimSpace(keys) == "" {
		return nil, ErrNoKeys
	}

	aeads := map[int]cipher.AEAD{}

	for _, pair := range strings.Split(keys, ",") {
		versionText, encodedKey, found := strings.Cut(strings.TrimSpace(pair), ":")
		if !found {
			return nil, fmt.Errorf("crypto: key %q must look like <version>:<base64 key>", pair)
		}

		version, err := strconv.Atoi(versionText)
		if err != nil || version < 1 {
			return nil, fmt.Errorf("crypto: invalid key version %q", versionText)
		}

		key, err := base64.StdEncoding.DecodeString(encodedKey)
		if err != nil || len(key) != keySize {
			return nil, fmt.Errorf("crypto: key version %d must be %d bytes, base64 encoded", version, keySize)
		}

		block, err := aes.NewCipher(key)
		if err != nil {
			return nil, err
		}

		aead, err := cipher.NewGCM(block)
		if err != nil {
			return nil, err
		}

		aeads[version] = aead
	}

	if _, ok := aeads[activeVersion]; !ok {
		return nil, fmt.Errorf("crypto: active key version %d is not in the key list", activeVersion)
	}

	return &Cipher{aeads: aeads, activeVersion: activeVersion}, nil
}

// Encrypt returns "v<version>:" + base64url(nonce || ciphertext).
func (c *Cipher) Encrypt(plaintext []byte) (string, error) {
	aead := c.aeads[c.activeVersion]

	nonce := make([]byte, aead.NonceSize())
	if _, err := rand.Read(nonce); err != nil {
		return "", err
	}

	sealed := aead.Seal(nonce, nonce, plaintext, nil)

	return versionPrefix + strconv.Itoa(c.activeVersion) + ":" + base64.RawURLEncoding.EncodeToString(sealed), nil
}

func (c *Cipher) Decrypt(value string) ([]byte, error) {
	header, encoded, found := strings.Cut(value, ":")
	if !found || !strings.HasPrefix(header, versionPrefix) {
		return nil, ErrMalformedCipher
	}

	version, err := strconv.Atoi(strings.TrimPrefix(header, versionPrefix))
	if err != nil {
		return nil, ErrMalformedCipher
	}

	aead, ok := c.aeads[version]
	if !ok {
		return nil, ErrUnknownVersion
	}

	sealed, err := base64.RawURLEncoding.DecodeString(encoded)
	if err != nil || len(sealed) < aead.NonceSize() {
		return nil, ErrMalformedCipher
	}

	nonce, ciphertext := sealed[:aead.NonceSize()], sealed[aead.NonceSize():]

	plaintext, err := aead.Open(nil, nonce, ciphertext, nil)
	if err != nil {
		return nil, fmt.Errorf("crypto: decrypt failed: %w", err)
	}

	return plaintext, nil
}

func (c *Cipher) EncryptString(plaintext string) (string, error) {
	return c.Encrypt([]byte(plaintext))
}

func (c *Cipher) DecryptString(value string) (string, error) {
	plaintext, err := c.Decrypt(value)
	return string(plaintext), err
}

// GenerateKey returns a new random AES-256 key, base64 encoded, for CRYPTO_KEYS.
func GenerateKey() (string, error) {
	key := make([]byte, keySize)
	if _, err := rand.Read(key); err != nil {
		return "", err
	}

	return base64.StdEncoding.EncodeToString(key), nil
}

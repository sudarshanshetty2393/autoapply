package crypto

import (
	"encoding/base64"
	"errors"
	"strconv"
	"strings"
	"testing"
)

func newTestCipher(t *testing.T, active int, versions ...int) *Cipher {
	t.Helper()

	pairs := make([]string, 0, len(versions))
	for _, v := range versions {
		key, err := GenerateKey()
		if err != nil {
			t.Fatal(err)
		}
		pairs = append(pairs, strconv.Itoa(v)+":"+key)
	}

	c, err := NewCipher(strings.Join(pairs, ","), active)
	if err != nil {
		t.Fatalf("NewCipher: %v", err)
	}

	return c
}

func TestEncryptDecryptRoundTrip(t *testing.T) {
	c := newTestCipher(t, 1, 1)

	enc, err := c.EncryptString("+91 98765 43210")
	if err != nil {
		t.Fatal(err)
	}

	if !strings.HasPrefix(enc, "v1:") || strings.Contains(enc, "98765") {
		t.Fatalf("ciphertext %q should be versioned and hide the plaintext", enc)
	}

	got, err := c.DecryptString(enc)
	if err != nil || got != "+91 98765 43210" {
		t.Fatalf("DecryptString = %q, %v", got, err)
	}

	again, _ := c.EncryptString("+91 98765 43210")
	if again == enc {
		t.Error("two encryptions of the same value must differ (random nonce)")
	}
}

func TestDecryptRejectsTampering(t *testing.T) {
	c := newTestCipher(t, 1, 1)
	enc, _ := c.EncryptString("secret")

	sealed, err := base64.RawURLEncoding.DecodeString(strings.TrimPrefix(enc, "v1:"))
	if err != nil {
		t.Fatal(err)
	}

	sealed[len(sealed)-1] ^= 0x01
	tampered := "v1:" + base64.RawURLEncoding.EncodeToString(sealed)

	if _, err := c.DecryptString(tampered); err == nil {
		t.Error("tampered ciphertext must fail to decrypt")
	}

	for _, bad := range []string{"", "nocolon", "x1:abc", "v9:abc", "v1:!!!"} {
		if _, err := c.DecryptString(bad); err == nil {
			t.Errorf("DecryptString(%q) should fail", bad)
		}
	}
}

func TestKeyRotation(t *testing.T) {
	key1, _ := GenerateKey()
	key2, _ := GenerateKey()

	oldCipher, err := NewCipher("1:"+key1, 1)
	if err != nil {
		t.Fatal(err)
	}

	oldValue, _ := oldCipher.EncryptString("old data")

	rotated, err := NewCipher("1:"+key1+",2:"+key2, 2)
	if err != nil {
		t.Fatal(err)
	}

	if got, err := rotated.DecryptString(oldValue); err != nil || got != "old data" {
		t.Fatalf("old value after rotation = %q, %v", got, err)
	}

	newValue, _ := rotated.EncryptString("new data")
	if !strings.HasPrefix(newValue, "v2:") {
		t.Errorf("new value %q should use key v2", newValue)
	}

	if _, err := oldCipher.DecryptString(newValue); !errors.Is(err, ErrUnknownVersion) {
		t.Errorf("old cipher reading v2 data: err = %v, want ErrUnknownVersion", err)
	}
}

func TestNewCipherValidation(t *testing.T) {
	key, _ := GenerateKey()

	cases := map[string]struct {
		keys   string
		active int
	}{
		"empty":            {"", 1},
		"no version":       {key, 1},
		"bad version":      {"x:" + key, 1},
		"short key":        {"1:c2hvcnQ=", 1},
		"active not found": {"1:" + key, 2},
	}

	for name, tc := range cases {
		if _, err := NewCipher(tc.keys, tc.active); err == nil {
			t.Errorf("%s: expected error", name)
		}
	}
}

func TestEncryptedString(t *testing.T) {
	SetDefaultCipher(newTestCipher(t, 1, 1))

	stored, err := EncryptedString("Bengaluru, 560001").Value()
	if err != nil {
		t.Fatal(err)
	}

	text, ok := stored.(string)
	if !ok || strings.Contains(text, "Bengaluru") {
		t.Fatalf("stored value %v should be ciphertext", stored)
	}

	var got EncryptedString
	if err := got.Scan([]byte(text)); err != nil || got != "Bengaluru, 560001" {
		t.Fatalf("Scan = %q, %v", got, err)
	}

	if err := got.Scan(nil); err != nil || got != "" {
		t.Errorf("Scan(nil) = %q, %v", got, err)
	}
}

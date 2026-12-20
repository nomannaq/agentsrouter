package accounts

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"fmt"
	"strconv"
	"strings"
)

// Keyring holds the current and previous provider sealing keys.
type Keyring struct {
	current uint8
	keys    map[uint8][]byte
}

// NewKeyring validates and copies the provider sealing keys.
func NewKeyring(current uint8, keys map[uint8][]byte) (Keyring, error) {
	if _, ok := keys[current]; current == 0 || !ok {
		return Keyring{}, fmt.Errorf("accounts: new keyring: missing or invalid current version: %w", ErrInvalidKeyring)
	}

	copied := make(map[uint8][]byte, len(keys))
	for version, key := range keys {
		if version == 0 || len(key) != 32 {
			return Keyring{}, fmt.Errorf("accounts: new keyring: invalid key version or length: %w", ErrInvalidKeyring)
		}
		copied[version] = bytes.Clone(key)
	}
	return Keyring{current: current, keys: copied}, nil
}

// ParseKeyring reads comma-separated version:base64 entries with the current key first.
func ParseKeyring(s string) (Keyring, error) {
	var current uint8
	keys := make(map[uint8][]byte)
	for entry := range strings.SplitSeq(s, ",") {
		versionText, encoded, ok := strings.Cut(strings.TrimSpace(entry), ":")
		version, err := strconv.ParseUint(versionText, 10, 8)
		if !ok || err != nil || version == 0 {
			return Keyring{}, fmt.Errorf("accounts: parse keyring: invalid entry or version: %w", ErrInvalidKeyring)
		}
		v := uint8(version)
		if _, exists := keys[v]; exists {
			return Keyring{}, fmt.Errorf("accounts: parse keyring: duplicate version: %w", ErrInvalidKeyring)
		}
		key, err := base64.StdEncoding.Strict().DecodeString(encoded)
		if err != nil || len(key) != 32 || strings.ContainsAny(encoded, "\r\n") {
			return Keyring{}, fmt.Errorf("accounts: parse keyring: expected a base64-encoded 32-byte key: %w", ErrInvalidKeyring)
		}
		if current == 0 {
			current = v
		}
		keys[v] = key
	}
	return NewKeyring(current, keys)
}

func (k Keyring) seal(aad, plaintext []byte) (version uint8, ciphertext []byte, err error) {
	gcm, err := providerKeyCipher(k.keys[k.current])
	if err != nil {
		return 0, nil, fmt.Errorf("accounts: seal provider key: %w", ErrInvalidKeyring)
	}
	return k.current, gcm.Seal(nil, nil, plaintext, aad), nil //nolint:gosec // G407: NewGCMWithRandomNonce makes a random nonce per Seal and requires nil here
}

func (k Keyring) open(version uint8, aad, ciphertext []byte) ([]byte, error) {
	gcm, err := providerKeyCipher(k.keys[version])
	if err != nil {
		return nil, fmt.Errorf("accounts: open provider key: %w", ErrSealedKey)
	}
	plaintext, err := gcm.Open(nil, nil, ciphertext, aad)
	if err != nil {
		return nil, fmt.Errorf("accounts: open provider key: %w", ErrSealedKey)
	}
	return plaintext, nil
}

func providerKeyCipher(key []byte) (cipher.AEAD, error) {
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	return cipher.NewGCMWithRandomNonce(block)
}

// providerKeyAAD encodes the permanent binding between a ciphertext and its row.
func providerKeyAAD(orgID int64, providerID string, kid []byte) []byte {
	return []byte("agentsrouter/provider-key/v1\x00" + strconv.FormatInt(orgID, 10) + "\x00" + providerID + "\x00" + hex.EncodeToString(kid))
}

// Format keeps key bytes out of logs and error messages, whatever the verb.
func (k Keyring) Format(f fmt.State, _ rune) {
	_, _ = fmt.Fprintf(f, "accounts.Keyring{current: %d, versions: %d}", k.current, len(k.keys))
}

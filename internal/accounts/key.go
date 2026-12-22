package accounts

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base32"
	"encoding/binary"
	"encoding/hex"
	"hash/crc32"
	"strings"
)

const (
	keyPrefix      = "ar_live_"
	codePrefix     = "ar_code_"
	accessPrefix   = "ar_at_"
	refreshPrefix  = "ar_rt_"
	secretLength   = 26
	checksumLength = 7
)

// keyChecksum is base32 with no padding: 4 bytes encode to 7 characters.
var keyChecksum = base32.StdEncoding.WithPadding(base32.NoPadding)

// newKey builds an API key from a 26-character secret, as crypto/rand.Text returns.
func newKey(secret string) string {
	return newCredential(keyPrefix, secret)
}

// newCredential builds a key, code or token: its prefix, the secret and a checksum.
func newCredential(prefix, secret string) string {
	body := prefix + secret

	return body + checksum(body)
}

func checksum(body string) string {
	sum := crc32.ChecksumIEEE([]byte(body))
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], sum)

	return keyChecksum.EncodeToString(buf[:])
}

func validFormat(key string) bool {
	return validCredential(keyPrefix, key)
}

// validCredential reports whether s has the prefix, a secret from rand.Text's
// alphabet, and a checksum of that prefix and secret.
func validCredential(prefix, s string) bool {
	n := len(prefix) + secretLength + checksumLength
	if len(s) != n || !strings.HasPrefix(s, prefix) {
		return false
	}
	if !base32Secret(s[len(prefix) : len(prefix)+secretLength]) {
		return false
	}

	return s[n-checksumLength:] == checksum(s[:n-checksumLength])
}

func base32Secret(s string) bool {
	for i := 0; i < len(s); i++ {
		c := s[i]
		if (c < 'A' || c > 'Z') && (c < '2' || c > '7') {
			return false
		}
	}

	return true
}

// hashKey is the lowercase hex HMAC-SHA256 of key, keyed with secret.
func hashKey(secret []byte, key string) string {
	mac := hmac.New(sha256.New, secret)
	_, _ = mac.Write([]byte(key))

	return hex.EncodeToString(mac.Sum(nil))
}

// displayPrefix is the part of a key that can be shown after creation.
func displayPrefix(key string) string {
	return key[:12]
}

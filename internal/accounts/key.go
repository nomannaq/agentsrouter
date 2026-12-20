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
	secretLength   = 26
	checksumLength = 7
)

// keyChecksum is base32 with no padding: 4 bytes encode to 7 characters.
var keyChecksum = base32.StdEncoding.WithPadding(base32.NoPadding)

// newKey builds an API key from a 26-character secret, as crypto/rand.Text returns.
func newKey(secret string) string {
	body := keyPrefix + secret

	return body + checksum(body)
}

func checksum(body string) string {
	sum := crc32.ChecksumIEEE([]byte(body))
	var buf [4]byte
	binary.BigEndian.PutUint32(buf[:], sum)

	return keyChecksum.EncodeToString(buf[:])
}

// validFormat reports whether key has the prefix, a secret from rand.Text's
// alphabet, and a checksum of that prefix and secret.
func validFormat(key string) bool {
	n := len(keyPrefix) + secretLength + checksumLength
	if len(key) != n || !strings.HasPrefix(key, keyPrefix) {
		return false
	}
	secret := key[len(keyPrefix) : len(keyPrefix)+secretLength]
	if !base32Secret(secret) {
		return false
	}

	return key[n-checksumLength:] == checksum(key[:n-checksumLength])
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

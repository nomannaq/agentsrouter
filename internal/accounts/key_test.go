package accounts

import (
	"bytes"
	"crypto/rand"
	"strings"
	"testing"
)

func TestNewKey(t *testing.T) {
	wantLen := len(keyPrefix) + secretLength + checksumLength
	for range 32 {
		key := newKey(rand.Text())
		if !strings.HasPrefix(key, keyPrefix) || len(key) != wantLen || !validFormat(key) {
			t.Fatalf("newKey length %d, valid %v, want length %d with prefix %s", len(key), validFormat(key), wantLen, keyPrefix)
		}
	}
}

func TestValidFormatRejectsAChangedCharacter(t *testing.T) {
	key := []byte(newKey(rand.Text()))
	for i := range key {
		changed := append([]byte(nil), key...)
		if changed[i] == 'A' {
			changed[i] = 'B'
		} else {
			changed[i] = 'A'
		}
		if validFormat(string(changed)) {
			t.Fatalf("position %d still valid", i)
		}
	}
}

func TestValidFormatRejectsABadShape(t *testing.T) {
	secret := rand.Text()
	key := newKey(secret)

	body := "ar_test_" + secret
	if validFormat(body + checksum(body)) {
		t.Fatal("wrong prefix")
	}
	if validFormat(key+"A") || validFormat(key[:len(key)-1]) || validFormat("") {
		t.Fatal("wrong length")
	}

	lower := []byte(secret)
	lower[0] = 'b'
	if validFormat(newKey(string(lower))) {
		t.Fatal("lowercase secret")
	}
	for _, c := range []byte{'0', '1', '8', '9'} {
		bad := []byte(secret)
		bad[0] = c
		if validFormat(newKey(string(bad))) {
			t.Fatalf("secret starting with %q", c)
		}
	}
}

func TestHashKey(t *testing.T) {
	key := newKey(rand.Text())
	secret := bytes.Repeat([]byte{1}, 32)
	other := bytes.Repeat([]byte{2}, 32)

	got := hashKey(secret, key)
	if hashKey(secret, key) != got {
		t.Fatal("hash changed for the same secret")
	}
	if hashKey(other, key) == got {
		t.Fatal("same hash for a different secret")
	}
	if got == key {
		t.Fatal("hash equals the key")
	}
	if len(got) != 64 || got != strings.ToLower(got) {
		t.Fatalf("hash length %d, want 64 lowercase hex characters", len(got))
	}
}

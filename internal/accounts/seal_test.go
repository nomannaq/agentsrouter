package accounts

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"testing"
)

func TestSealRoundTrip(t *testing.T) {
	keyring := mustKeyring(t, 1, map[uint8][]byte{1: make([]byte, 32)})
	aad := providerKeyAAD(42, "exa", []byte{1, 2, 3})
	plaintext := []byte("test-only provider credential")
	seen := make(map[string]bool)
	for range 10 {
		version, ciphertext := mustSeal(t, keyring, aad, plaintext)
		if version != 1 {
			t.Fatalf("version = %d, want 1", version)
		}
		if bytes.Contains(ciphertext, plaintext) {
			t.Fatal("ciphertext contains plaintext")
		}
		if seen[string(ciphertext)] {
			t.Fatal("seal repeated ciphertext")
		}
		seen[string(ciphertext)] = true

		got, err := keyring.open(version, aad, ciphertext)
		if err != nil || !bytes.Equal(got, plaintext) {
			t.Fatalf("round trip failed: %v", err)
		}
	}
}

func TestSealRejectsChangedBindingAndCiphertext(t *testing.T) {
	keyring := mustKeyring(t, 1, map[uint8][]byte{1: make([]byte, 32)})
	aad := providerKeyAAD(42, "exa", []byte{1, 2, 3})
	version, ciphertext := mustSeal(t, keyring, aad, []byte("test-only provider credential"))

	for _, tt := range []struct {
		name       string
		version    uint8
		aad        []byte
		ciphertext []byte
	}{
		{"wrong org", version, providerKeyAAD(43, "exa", []byte{1, 2, 3}), ciphertext},
		{"wrong provider", version, providerKeyAAD(42, "tavily", []byte{1, 2, 3}), ciphertext},
		{"wrong kid", version, providerKeyAAD(42, "exa", []byte{1, 2, 4}), ciphertext},
		{"truncated", version, aad, ciphertext[:len(ciphertext)-1]},
		{"empty", version, aad, nil},
		{"unknown version", 2, aad, ciphertext},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := keyring.open(tt.version, tt.aad, tt.ciphertext)
			if got != nil || !errors.Is(err, ErrSealedKey) {
				t.Fatalf("open error = %v, want ErrSealedKey and no plaintext", err)
			}
		})
	}

	for i := range ciphertext {
		tampered := bytes.Clone(ciphertext)
		tampered[i] ^= 1
		got, err := keyring.open(version, aad, tampered)
		if got != nil || !errors.Is(err, ErrSealedKey) {
			t.Fatalf("flipped byte %d: open error = %v, want ErrSealedKey and no plaintext", i, err)
		}
	}
}

func TestKeyringRotation(t *testing.T) {
	oldKey := make([]byte, 32)
	newKey := bytes.Repeat([]byte{1}, 32)
	old := mustKeyring(t, 1, map[uint8][]byte{1: oldKey})
	rotating := mustKeyring(t, 2, map[uint8][]byte{1: oldKey, 2: newKey})
	rotated := mustKeyring(t, 2, map[uint8][]byte{2: newKey})
	aad := providerKeyAAD(42, "exa", []byte{1, 2, 3})
	plaintext := []byte("test-only provider credential")

	oldVersion, oldCiphertext := mustSeal(t, old, aad, plaintext)
	if got, err := rotating.open(oldVersion, aad, oldCiphertext); err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("opening with retained key failed: %v", err)
	}

	newVersion, newCiphertext := mustSeal(t, rotating, aad, plaintext)
	if newVersion != 2 {
		t.Fatalf("version = %d, want 2", newVersion)
	}
	if got, err := rotated.open(newVersion, aad, newCiphertext); err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("opening with current key failed: %v", err)
	}
	if _, err := rotated.open(oldVersion, aad, oldCiphertext); !errors.Is(err, ErrSealedKey) {
		t.Fatalf("opening with retired key: %v, want ErrSealedKey", err)
	}
}

func TestParseKeyring(t *testing.T) {
	key := make([]byte, 32)
	otherKey := bytes.Repeat([]byte{1}, 32)
	encoded := base64.StdEncoding.EncodeToString(key)
	otherEncoded := base64.StdEncoding.EncodeToString(otherKey)
	for _, tt := range []struct {
		name    string
		input   string
		current uint8
		count   int
	}{
		{"one key", "1:" + encoded, 1, 1},
		{"first entry current", " \t2:" + encoded + " , 255:" + otherEncoded + " \t", 2, 2},
		{"empty", "", 0, 0},
		{"whitespace", " \t", 0, 0},
		{"missing separator", "1" + encoded, 0, 0},
		{"extra separator", "1:" + encoded + ":extra", 0, 0},
		{"trailing comma", "1:" + encoded + ",", 0, 0},
		{"empty middle entry", "1:" + encoded + ",,2:" + otherEncoded, 0, 0},
		{"missing version", ":" + encoded, 0, 0},
		{"zero version", "0:" + encoded, 0, 0},
		{"negative version", "-1:" + encoded, 0, 0},
		{"overflow version", "256:" + encoded, 0, 0},
		{"non-numeric version", "bad:" + encoded, 0, 0},
		{"duplicate version", "1:" + encoded + ",1:" + otherEncoded, 0, 0},
		{"bad base64", "1:" + encoded + "!", 0, 0},
		{"embedded newline", "1:" + encoded[:10] + "\n" + encoded[10:], 0, 0},
		{"missing key", "1:", 0, 0},
		{"short key", "1:" + base64.StdEncoding.EncodeToString(make([]byte, 31)), 0, 0},
		{"long key", "1:" + base64.StdEncoding.EncodeToString(make([]byte, 33)), 0, 0},
	} {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseKeyring(tt.input)
			if tt.current != 0 {
				if err != nil || got.current != tt.current || len(got.keys) != tt.count ||
					!bytes.Equal(got.keys[tt.current], key) {
					t.Fatalf("parse failed or returned the wrong keyring: %v", err)
				}
				if tt.count > 1 && !bytes.Equal(got.keys[255], otherKey) {
					t.Fatal("previous key was not preserved")
				}
				return
			}
			if !errors.Is(err, ErrInvalidKeyring) {
				t.Fatal("expected ErrInvalidKeyring")
			}
			for entry := range strings.SplitSeq(tt.input, ",") {
				_, candidate, _ := strings.Cut(strings.TrimSpace(entry), ":")
				if candidate != "" && strings.Contains(err.Error(), candidate) {
					t.Fatal("error contains input key text")
				}
			}
			if strings.Contains(err.Error(), encoded) || strings.Contains(err.Error(), otherEncoded) ||
				(strings.TrimSpace(tt.input) != "" && strings.Contains(err.Error(), tt.input)) {
				t.Fatal("error contains keyring input")
			}
		})
	}
}

func TestNewKeyringRejectsInvalidKeys(t *testing.T) {
	key := make([]byte, 32)
	for _, tt := range []struct {
		name    string
		current uint8
		keys    map[uint8][]byte
	}{
		{"no keys", 1, nil},
		{"zero current", 0, map[uint8][]byte{0: key}},
		{"missing current", 2, map[uint8][]byte{1: key}},
		{"zero previous version", 1, map[uint8][]byte{0: key, 1: key}},
		{"short current key", 1, map[uint8][]byte{1: make([]byte, 31)}},
		{"long previous key", 1, map[uint8][]byte{1: key, 2: make([]byte, 33)}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := NewKeyring(tt.current, tt.keys); !errors.Is(err, ErrInvalidKeyring) {
				t.Fatalf("NewKeyring error = %v, want ErrInvalidKeyring", err)
			}
		})
	}
}

func TestNewKeyringCopiesKeys(t *testing.T) {
	key := make([]byte, 32)
	keys := map[uint8][]byte{1: key}
	keyring := mustKeyring(t, 1, keys)
	original := mustKeyring(t, 1, map[uint8][]byte{1: bytes.Clone(key)})
	key[0] = 1
	delete(keys, 1)

	plaintext := []byte("test-only provider credential")
	version, ciphertext := mustSeal(t, keyring, nil, plaintext)
	if got, err := original.open(version, nil, ciphertext); err != nil || !bytes.Equal(got, plaintext) {
		t.Fatalf("opening with original key bytes failed: %v", err)
	}
}

func TestZeroKeyring(t *testing.T) {
	var keyring Keyring
	if _, _, err := keyring.seal(nil, nil); !errors.Is(err, ErrInvalidKeyring) {
		t.Fatalf("seal error = %v, want ErrInvalidKeyring", err)
	}
	if _, err := keyring.open(0, nil, nil); !errors.Is(err, ErrSealedKey) {
		t.Fatalf("open error = %v, want ErrSealedKey", err)
	}
}

func TestNewRejectsZeroKeyring(t *testing.T) {
	if _, err := New(make([]byte, 32), Keyring{}, func(string) bool { return false }); !errors.Is(err, ErrInvalidKeyring) {
		t.Fatalf("New error = %v, want ErrInvalidKeyring", err)
	}
}

func TestProviderKeyAAD(t *testing.T) {
	got := providerKeyAAD(1234567890123, "exa", []byte{0x00, 0xab, 0xcd, 0xef})
	want := []byte("agentsrouter/provider-key/v1\x001234567890123\x00exa\x0000abcdef")
	if !bytes.Equal(got, want) {
		t.Fatalf("AAD = %q, want %q", got, want)
	}
}

func mustKeyring(t *testing.T, current uint8, keys map[uint8][]byte) Keyring {
	t.Helper()
	keyring, err := NewKeyring(current, keys)
	if err != nil {
		t.Fatal(err)
	}
	return keyring
}

func mustSeal(t *testing.T, keyring Keyring, aad, plaintext []byte) (uint8, []byte) {
	t.Helper()
	version, ciphertext, err := keyring.seal(aad, plaintext)
	if err != nil {
		t.Fatal(err)
	}
	return version, ciphertext
}

func TestKeyringFormatHidesKeys(t *testing.T) {
	keyring := mustKeyring(t, 1, map[uint8][]byte{1: bytes.Repeat([]byte{0xab}, 32)})
	for _, verb := range []string{"%v", "%+v", "%#v", "%s", "%x", "%d"} {
		out := fmt.Sprintf(verb, keyring)
		if strings.Contains(out, "171") || strings.Contains(out, "abab") || strings.Contains(out, "q6ur") {
			t.Fatalf("%s leaks key bytes: %s", verb, out)
		}
	}
}

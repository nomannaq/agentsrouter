package catalog

import (
	"encoding/json"
	"net/http"
	"strings"
)

// KeyCheck is a documented free call that tells a working key from a bad
// one. A provider without one has no free check: its keys stay unverified
// until their first real call.
type KeyCheck struct {
	// BaseURL replaces the provider's base_url when the check lives on another
	// host of the provider's own domain. Empty means the provider's.
	BaseURL string `yaml:"base_url"`
	Method  Method
	Path    string
	// Require is a dotted response field a good answer carries, not null, for
	// providers that answer 200 to a missing or bad key.
	Require string
	// Source is the provider's page saying the call is free; CheckedAt is when we read it.
	Source    string
	CheckedAt string `yaml:"checked_at"`
}

type KeyStatus string

const (
	KeyValid    KeyStatus = "valid"    // the provider accepted the key
	KeyRejected KeyStatus = "rejected" // 401 or 403: the key is wrong or revoked
	KeyUnknown  KeyStatus = "unknown"  // anything else: rate limit, outage, redirect, odd answer
)

// KeyCheckURL is where to send the check, or "" if the provider has none.
// Like tool calls, it is built only from catalog data.
func (p Provider) KeyCheckURL() string {
	if p.KeyCheck == nil {
		return ""
	}
	base := p.KeyCheck.BaseURL
	if base == "" {
		base = p.BaseURL
	}
	return base + p.KeyCheck.Path
}

// Result reads the check's answer. The caller must not follow redirects: a
// redirect to a login page is not an accepted key.
func (k KeyCheck) Result(status int, body []byte) KeyStatus {
	switch {
	case status == http.StatusUnauthorized || status == http.StatusForbidden:
		return KeyRejected
	case status < 200 || status > 299:
		return KeyUnknown
	case k.Require == "":
		return KeyValid
	}
	var node any
	if json.Unmarshal(body, &node) != nil {
		return KeyUnknown
	}
	for key := range strings.SplitSeq(k.Require, ".") {
		object, _ := node.(map[string]any)
		node = object[key]
	}
	if node == nil {
		return KeyUnknown
	}
	return KeyValid
}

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
	// BaseURL can change the base path, while retaining the provider's origin.
	BaseURL     string `yaml:"base_url"`
	Method      Method
	Path        string
	ContentType string `yaml:"content_type"`
	Forbidden   KeyCheckError

	// Require names a non-null field in the authenticated HTTP 200 response.
	Require string
	// RequireAlternate supports a second documented location for that field.
	RequireAlternate string `yaml:"require_alternate"`
	// Source is the provider's page saying the call is free; CheckedAt is when we read it.
	Source    string
	CheckedAt string `yaml:"checked_at"`
}

// KeyCheckError identifies a documented invalid-key response on HTTP 403.
// A zero value leaves every 403 unverified.
type KeyCheckError struct {
	Field string // dotted response field containing the code
	Code  string // exact provider error code
}

type KeyStatus string

const (
	KeyValid    KeyStatus = "valid"    // the provider accepted the key
	KeyRejected KeyStatus = "rejected" // the provider rejected the credential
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
	case status == http.StatusUnauthorized:
		return KeyRejected
	case status == http.StatusForbidden && k.Forbidden.Code != "":
		code, _ := keyCheckField(body, k.Forbidden.Field).(string)
		if code == k.Forbidden.Code {
			return KeyRejected
		}
		return KeyUnknown
	case status != http.StatusOK || k.Require == "":
		return KeyUnknown
	case keyCheckField(body, k.Require) != nil:
		return KeyValid
	case k.RequireAlternate != "" && keyCheckField(body, k.RequireAlternate) != nil:
		return KeyValid
	default:
		return KeyUnknown
	}
}

func keyCheckField(body []byte, path string) any {
	var node any
	if json.Unmarshal(body, &node) != nil {
		return nil
	}
	for key := range strings.SplitSeq(path, ".") {
		object, _ := node.(map[string]any)
		node = object[key]
	}
	return node
}

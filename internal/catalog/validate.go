package catalog

import (
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"app/internal/money"
)

var (
	idPattern           = regexp.MustCompile("^[a-z0-9]+(-[a-z0-9]+)*$")
	responsePattern     = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]*(\.[a-zA-Z_][a-zA-Z_0-9]*)*$`)
	unitResponsePattern = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z_0-9]*(\.([a-zA-Z_][a-zA-Z_0-9]*|0|[1-9][0-9]*))*$`)
)

type problems struct {
	scope string
	errs  []error
}

func (v *problems) add(format string, args ...any) {
	v.errs = append(v.errs, fmt.Errorf("catalog: %s: %s", v.scope, fmt.Sprintf(format, args...)))
}

func validate(file string, p Provider, now time.Time) []error {
	v := problems{scope: file}
	if !ValidID(p.ID) || file != p.ID+".yaml" {
		v.add("invalid provider id or filename")
	}
	if blank(p.Name) || blank(p.Homepage) {
		v.add("name and homepage required")
	}
	if !validBaseURL(p.BaseURL) {
		v.add("invalid base_url")
	}
	switch p.Auth.Type {
	case AuthBearer:
		if p.Auth.Name != "" {
			v.add("bearer forbids auth.name")
		}
	case AuthAccount:
		if p.Auth.Name != "" || p.KeyHint != "" || p.KeyCheck != nil {
			v.add("account forbids auth.name, key_hint and key_check")
		}
	case AuthHeader:
		if !headerPattern.MatchString(p.Auth.Name) || reservedHeader(p.Auth.Name) {
			v.add("auth.name must be a header name we don't control")
		}
	case AuthQuery:
		if !queryPattern.MatchString(p.Auth.Name) {
			v.add("auth.name must be a query parameter name")
		}
	case AuthBasic:
		if p.Auth.Name != "" {
			v.add("basic forbids auth.name")
		}
		switch p.Auth.Secret {
		case BasicPair:
			if blank(p.KeyHint) {
				v.add("key_hint required for basic pair")
			}
		case BasicUsername, BasicPassword:
		default:
			v.add("basic requires a valid auth.secret")
		}
	default:
		v.add("unknown auth.type")
	}
	if p.Auth.Type != AuthBasic && p.Auth.Secret != "" {
		v.add("auth.secret requires basic auth")
	}
	if p.UsesAccount() == blank(p.Access) {
		v.add("access is required with account auth, and only there")
	}
	switch p.DataRegion {
	case RegionEU, RegionUS, RegionGlobal:
		if !httpsURL(p.DataRegionSource) {
			v.add("https data_region_source required")
		}
	case RegionUnknown:
	default:
		v.add("unknown data_region")
	}
	v.approval(p.Approval, now)
	if p.KeyCheck != nil {
		v.keyCheck(*p.KeyCheck, p.BaseURL, now)
	}
	if len(p.Tools) == 0 {
		v.add("no tools")
	}
	seen := map[string]bool{}
	for _, t := range p.Tools {
		v.scope = file + " tool " + t.ID
		if !ValidID(t.ID) || seen[t.ID] {
			v.add("invalid or duplicate tool id")
		}
		seen[t.ID] = true
		v.tool(t, now)
		v.fixedRequest(t, p.Auth)
		// A parameter named like the key would let a caller send a second value.
		if p.Auth.Type == AuthQuery && slices.ContainsFunc(t.Params, func(q Param) bool { return q.Name == p.Auth.Name }) {
			v.add("param %q is the auth query name", p.Auth.Name)
		}
	}
	return v.errs
}

func (v *problems) approval(a Approval, now time.Time) {
	switch a.BYOK {
	case BYOKAllowed, BYOKDenied:
		if blank(a.BYOKEvidence) {
			v.add("approval.byok_evidence required")
		}
	case BYOKUnknown:
		if a.BYOKEvidence != "" {
			v.add("approval.byok_evidence requires a byok decision")
		}
	default:
		v.add("unknown approval.byok")
	}
	switch a.Resale {
	case ResaleTerms:
		if !httpsURL(a.ResaleEvidence) {
			v.add("https approval.resale_evidence required")
		}
	case ResaleAgreement:
		if blank(a.ResaleEvidence) || strings.Contains(a.ResaleEvidence, "://") {
			v.add("internal approval.resale_evidence required")
		}
	case ResaleNone:
		if a.ResaleEvidence != "" {
			v.add("approval.resale_evidence requires a resale decision")
		}
	default:
		v.add("unknown approval.resale")
	}
	if a.BYOK == BYOKUnknown && a.Resale == ResaleNone {
		if a.ReviewedAt != "" {
			v.add("approval.reviewed_at requires a decision")
		}
		return
	}
	reviewed, err := time.Parse(time.DateOnly, a.ReviewedAt)
	if err != nil || reviewed.After(now) {
		v.add("invalid approval.reviewed_at")
	}
}

func (v *problems) keyCheck(k KeyCheck, providerBase string, now time.Time) {
	switch k.Method {
	case MethodGET, MethodPOST:
	default:
		v.add("key_check: invalid method")
	}
	if k.BaseURL != "" && (!validBaseURL(k.BaseURL) || !sameSite(k.BaseURL, providerBase)) {
		v.add("key_check: base_url must match the provider's origin")
	}
	if k.ContentType != "" && k.ContentType != "application/json" {
		v.add("key_check: content_type must be application/json")
	}
	if k.Forbidden != (KeyCheckError{}) && (!responsePattern.MatchString(k.Forbidden.Field) || blank(k.Forbidden.Code)) {
		v.add("key_check: forbidden requires a valid field and code")
	}
	before := len(v.errs)
	v.path(k.Path, nil)
	if len(v.errs) != before {
		v.add("key_check: invalid path")
	}
	if !responsePattern.MatchString(k.Require) {
		v.add("key_check: require must be a dotted response field")
	}
	if k.RequireAlternate != "" && (!responsePattern.MatchString(k.RequireAlternate) || k.RequireAlternate == k.Require) {
		v.add("key_check: require_alternate must be a different dotted response field")
	}
	if !httpsURL(k.Source) {
		v.add("key_check: https source required")
	}
	date, err := time.Parse(time.DateOnly, k.CheckedAt)
	if err != nil || date.After(now.UTC().AddDate(0, 0, 1)) {
		v.add("key_check: invalid or future checked_at")
	}
}

// sameSite requires the exact origin to which the provider's credentials are sent.
func sameSite(a, b string) bool {
	ua, errA := url.Parse(a)
	ub, errB := url.Parse(b)
	if errA != nil || errB != nil {
		return false
	}
	return ua.Scheme == ub.Scheme && strings.EqualFold(ua.Host, ub.Host)
}

func blank(s string) bool { return strings.TrimSpace(s) == "" }

func (v *problems) fixedRequest(t Tool, auth Auth) {
	seen := make(map[string]bool, len(t.Headers))
	for name, value := range t.Headers {
		lower := strings.ToLower(name)
		if !headerPattern.MatchString(name) || reservedHeader(name) || lower == "authorization" ||
			strings.HasPrefix(lower, "proxy-") || (auth.Type == AuthHeader && strings.EqualFold(name, auth.Name)) {
			v.add("invalid fixed header name %q", name)
		}
		if seen[lower] {
			v.add("duplicate fixed header name %q", name)
		}
		seen[lower] = true
		if len(value) == 0 || len(value) > 1024 || strings.IndexFunc(value, func(r rune) bool { return r < ' ' || r > '~' }) >= 0 {
			v.add("invalid fixed header value for %q", name)
		}
	}
	for name, value := range t.Fixed {
		if blank(name) || (auth.Type == AuthQuery && name == auth.Name) || strings.Contains(t.Path, "{"+name+"}") ||
			slices.ContainsFunc(t.Params, func(param Param) bool { return param.Name == name }) {
			v.add("invalid fixed parameter name %q", name)
		}
		switch value.(type) {
		case string, int64, bool:
		default:
			v.add("invalid fixed parameter value for %q", name)
		}
	}
}

var (
	// headerPattern is an RFC 9110 token.
	headerPattern = regexp.MustCompile("^[!#$%&'*+.^_`|~0-9A-Za-z-]+$")
	queryPattern  = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
)

// reservedHeader names headers that frame the request, are hop-by-hop, or are ours.
func reservedHeader(name string) bool {
	name = strings.ToLower(name)
	switch name {
	case "host", "content-length", "content-type", "content-encoding", "transfer-encoding",
		"connection", "keep-alive", "te", "trailer", "upgrade", "proxy-authorization",
		"proxy-connection", "cookie":
		return true
	}
	return strings.HasPrefix(name, "x-ar-")
}

func validBaseURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != "" && u.User == nil &&
		!strings.ContainsAny(s, "?#") && !strings.HasSuffix(u.Path, "/")
}

func httpsURL(s string) bool {
	u, err := url.Parse(s)
	return err == nil && u.Scheme == "https" && u.Hostname() != ""
}

func (v *problems) tool(t Tool, now time.Time) {
	if blank(t.Name) || blank(t.Description) {
		v.add("name and description required")
	}
	if t.Category.Label() == "" {
		v.add("unknown category")
	}
	switch t.Method {
	case MethodGET, MethodPOST:
	default:
		v.add("invalid method")
	}
	if t.Timeout <= 0 || t.Timeout > 2*time.Minute {
		v.add("invalid timeout")
	}
	switch t.Guard {
	case GuardScan, GuardSkip:
	default:
		v.add("unknown guard")
	}
	params := v.params(t.Params)
	if !t.Exit && slices.ContainsFunc(t.Params, namesSite) {
		v.add("address requires exit")
	}
	v.path(t.Path, params)
	if _, err := t.exampleArgs(); err != nil {
		v.add("invalid example: %v", err)
	}
	v.pricing(t.Pricing, params, now)
}

// path allows {name} only as a whole segment filled from a required string or
// integer param. RequestPath escapes the value, so it stays inside that segment.
func (v *problems) path(path string, params map[string]Param) {
	for _, segment := range strings.Split(path, "/") {
		if !strings.ContainsAny(segment, "{}") {
			continue
		}
		m := placeholder.FindStringSubmatch(segment)
		if m == nil || m[0] != segment {
			v.add("invalid path placeholder")
			continue
		}
		if p := params[m[1]]; (p.Type != ParamString && p.Type != ParamInteger) || !p.Required {
			v.add("path placeholder %s needs a required string or integer param", m[0])
		}
	}
	rest := placeholder.ReplaceAllString(path, "x")
	if !strings.HasPrefix(rest, "/") || strings.Contains(rest, "//") || strings.Contains(rest, "..") || strings.ContainsAny(rest, "?#\\%{}") {
		v.add("invalid path")
	}
}

func (v *problems) params(list []Param) map[string]Param {
	params := map[string]Param{}
	for _, p := range list {
		if _, ok := params[p.Name]; ok || blank(p.Name) {
			v.add("empty or duplicate param %q", p.Name)
		}
		v.param(p)
		params[p.Name] = p
	}
	return params
}

func (v *problems) pricing(pricing Pricing, params map[string]Param, now time.Time) {
	if !httpsURL(pricing.Source) {
		v.add("invalid pricing source")
	}
	if _, err := money.ParseCurrency(string(pricing.Currency)); err != nil {
		v.add("unknown currency")
	}
	date, err := time.Parse(time.DateOnly, pricing.VerifiedAt)
	// A reviewer east of UTC may already be on the next calendar day.
	if err != nil || date.After(now.UTC().AddDate(0, 0, 1)) {
		v.add("invalid or future verified_at")
	}
	if pricing.Free {
		if len(pricing.Cost) != 0 || len(pricing.Price) != 0 {
			v.add("a free tool has no cost or price")
		}
		return
	}
	v.lines("cost", pricing.Cost, params)
	v.lines("price", pricing.Price, params)
}

func (v *problems) param(p Param) {
	if blank(p.Description) {
		v.add("%s: description required", p.Name)
	}
	if p.Type != ParamString && (p.Enum != nil || p.MaxLength != nil) {
		v.add("%s: enum and max_length require string", p.Name)
	}
	if p.Type != ParamInteger && (p.Min != nil || p.Max != nil) {
		v.add("%s: min and max require integer", p.Name)
	}
	if p.Type != ParamArray && (p.Items != nil || p.MinItems != nil || p.MaxItems != nil) {
		v.add("%s: items, min_items and max_items require array", p.Name)
	}
	if p.Type != ParamObject && p.Properties != nil {
		v.add("%s: properties require object", p.Name)
	}
	switch p.Address {
	case "":
	case AddressPage, AddressEmail, AddressDomain:
		if p.Type != ParamString || p.Enum != nil {
			v.add("%s: address requires a string without enum", p.Name)
		}
	default:
		v.add("%s: unknown address", p.Name)
	}
	switch p.Type {
	case ParamString:
		if p.Enum == nil && p.MaxLength == nil {
			v.add("%s: enum or max_length required", p.Name)
		}
		if p.MaxLength != nil && *p.MaxLength < 1 {
			v.add("%s: invalid max_length", p.Name)
		}
		if p.Enum != nil && !unique(p.Enum) {
			v.add("%s: empty or duplicate enum", p.Name)
		}
		for _, s := range p.Enum {
			if _, ok := p.check(s); !ok {
				v.add("%s: enum exceeds max_length", p.Name)
			}
		}
	case ParamInteger:
		if p.Min == nil || p.Max == nil || *p.Min > *p.Max {
			v.add("%s: invalid integer bounds", p.Name)
		}
	case ParamBoolean:
	case ParamArray:
		v.array(p)
	case ParamObject:
		if len(p.Properties) == 0 {
			v.add("%s: properties required", p.Name)
		}
		v.params(p.Properties)
	default:
		v.add("%s: unknown parameter type", p.Name)
	}
	if p.Default == nil {
		return
	}
	if p.Required {
		v.add("%s: required with default", p.Name)
	}
	if _, ok := p.check(p.Default); !ok {
		v.add("%s: invalid default", p.Name)
	}
}

func (v *problems) array(p Param) {
	if p.Items == nil || p.MaxItems == nil || *p.MaxItems < 1 {
		v.add("%s: items and positive max_items required", p.Name)
		return
	}
	if p.MinItems != nil && (*p.MinItems < 0 || *p.MinItems > *p.MaxItems) {
		v.add("%s: invalid min_items", p.Name)
	}
	item := *p.Items
	if item.Name != "" || item.Required || item.Default != nil {
		v.add("%s: items take only a type and its limits", p.Name)
	}
	item.Name = p.Name + "[]"
	if blank(item.Description) {
		item.Description = p.Description
	}
	v.param(item)
}

func unique(values []string) bool {
	seen := map[string]bool{}
	for _, s := range values {
		if seen[s] {
			return false
		}
		seen[s] = true
	}
	return len(values) > 0
}

func (v *problems) lines(kind string, lines []PriceLine, params map[string]Param) {
	if len(lines) == 0 {
		v.add("%s required", kind)
		return
	}
	seen := map[string]bool{}
	start := len(v.errs)
	for _, line := range lines {
		if blank(line.Name) || seen[line.Name] {
			v.add("%s: empty or duplicate line name %q", kind, line.Name)
		}
		seen[line.Name] = true
		v.line(kind, line, params)
	}
	if len(v.errs) != start {
		return
	}
	if !hasCoverage(lines, params) {
		v.add("%s: zero or overflowing charge", kind)
	}
}

func (v *problems) line(kind string, line PriceLine, params map[string]Param) {
	if line.AmountMicro < 1 || line.AmountMicro > 1_000_000_000 {
		v.add("%s %s: invalid amount_micro", kind, line.Name)
	}
	if w := line.When; w != nil && !validWhen(params[w.Param], w.In) {
		v.add("%s %s: invalid when", kind, line.Name)
	}
	u := line.Units
	if u == nil {
		return
	}
	if !validUnits(params[u.Param]) || !unitResponsePattern.MatchString(u.Response) || u.Free < 0 || u.Per < 1 {
		v.add("%s %s: invalid units", kind, line.Name)
	}
}

// validUnits accepts a bounded integer, or a bounded array counted by its length.
func validUnits(p Param) bool {
	if !p.Required && p.Default == nil {
		return false
	}
	switch p.Type {
	case ParamInteger:
		return p.Min != nil && p.Max != nil
	case ParamArray:
		return p.MaxItems != nil
	case ParamString, ParamBoolean, ParamObject:
		return false
	default:
		return false
	}
}

// unitBounds gives the smallest and largest unit values a request can carry.
func unitBounds(p Param) (low, high any) {
	if p.Type != ParamArray {
		return *p.Min, *p.Max
	}
	n := 0
	if p.MinItems != nil {
		n = *p.MinItems
	}
	return make([]any, n), make([]any, *p.MaxItems)
}

func validWhen(p Param, values []string) bool {
	if p.Type != ParamString || (!p.Required && p.Default == nil) || !unique(values) {
		return false
	}
	for _, value := range values {
		if !slices.Contains(p.Enum, value) {
			return false
		}
	}
	return true
}

func hasCoverage(lines []PriceLine, params map[string]Param) bool {
	var enums []Param
	seen := map[string]bool{}
	low, high := Args{map[string]any{}}, Args{map[string]any{}}
	for _, line := range lines {
		if w := line.When; w != nil && !seen[w.Param] {
			seen[w.Param] = true
			enums = append(enums, params[w.Param])
		}
		if u := line.Units; u != nil {
			low.values[u.Param], high.values[u.Param] = unitBounds(params[u.Param])
		}
	}
	// Charges are monotone in unit counts. The endpoints catch free calls and overflow.
	return covered(lines, enums, low) && covered(lines, enums, high)
}

func covered(lines []PriceLine, enums []Param, args Args) bool {
	if len(enums) == 0 {
		n, err := MaxCharge(lines, args)
		return err == nil && n > 0
	}
	p := enums[0]
	for _, value := range p.Enum {
		args.values[p.Name] = value
		if !covered(lines, enums[1:], args) {
			return false
		}
	}
	return true
}

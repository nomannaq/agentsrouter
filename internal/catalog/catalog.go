// Package catalog loads provider definitions and validates and prices tool calls.
package catalog

import "time"

// Micro is an amount in millionths of a currency unit (1 USD = 1_000_000 micro-USD).
// Pricing.Currency says which currency a price line is in.
type Micro int64

type Currency string

const (
	CurrencyUSD Currency = "USD"
	CurrencyEUR Currency = "EUR"
)

type AuthType string

const (
	AuthBearer AuthType = "bearer"
	AuthHeader AuthType = "header"
	AuthQuery  AuthType = "query"
)

type Region string

const (
	RegionEU      Region = "eu"
	RegionUS      Region = "us"
	RegionGlobal  Region = "global"
	RegionUnknown Region = "unknown"
)

type BYOK string

const (
	BYOKUnknown BYOK = "unknown"
	BYOKDenied  BYOK = "denied"
	BYOKAllowed BYOK = "allowed"
)

type Resale string

const (
	ResaleNone      Resale = "none"
	ResaleTerms     Resale = "terms"
	ResaleAgreement Resale = "agreement"
)

type Category string

const (
	CategorySearch     Category = "search"
	CategoryScraping   Category = "scraping"
	CategoryEnrichment Category = "enrichment"
	CategoryData       Category = "data"
)

type Method string

const (
	MethodGET  Method = "GET"
	MethodPOST Method = "POST"
)

type Guard string

const (
	GuardScan Guard = "scan"
	GuardSkip Guard = "skip"
)

type ParamType string

const (
	ParamString  ParamType = "string"
	ParamInteger ParamType = "integer"
	ParamBoolean ParamType = "boolean"
	ParamArray   ParamType = "array"
	ParamObject  ParamType = "object"
)

type Provider struct {
	ID               string
	Name             string
	Homepage         string
	BaseURL          string   `yaml:"base_url"`
	Auth             Auth     `json:"-"`
	DataRegion       Region   `yaml:"data_region"`
	DataRegionSource string   `yaml:"data_region_source"`
	Approval         Approval `json:"-"`
	Tools            []Tool
}

type Approval struct {
	BYOK           BYOK   `yaml:"byok" json:"-"`
	BYOKEvidence   string `yaml:"byok_evidence" json:"-"`
	Resale         Resale `yaml:"resale" json:"-"`
	ResaleEvidence string `yaml:"resale_evidence" json:"-"`
	ReviewedAt     string `yaml:"reviewed_at" json:"-"`
}

// OwnKeyAllowed reports whether we may serve this provider with a customer's own key.
func (p Provider) OwnKeyAllowed() bool {
	switch p.Approval.BYOK {
	case BYOKAllowed:
		return true
	case BYOKUnknown, BYOKDenied:
		return false
	default:
		return false
	}
}

// OurKeyAllowed reports whether we may serve this provider on our key.
func (p Provider) OurKeyAllowed() bool {
	switch p.Approval.Resale {
	case ResaleTerms, ResaleAgreement:
		return true
	case ResaleNone:
		return false
	default:
		return false
	}
}

type Auth struct {
	Type AuthType `json:"-"`
	Name string   `json:"-"`
}

type Tool struct {
	ProviderID  string `yaml:"-"`
	ID          string
	Name        string
	Description string
	Category    Category
	Method      Method
	Path        string
	Timeout     time.Duration
	Guard       Guard
	Params      []Param
	Example     map[string]any
	Pricing     Pricing
}

type Param struct {
	Name        string
	Description string
	Type        ParamType
	Required    bool
	Enum        []string
	Min         *int64
	Max         *int64
	MaxLength   *int `yaml:"max_length"`
	Default     any
	// Items describes each element of an array; MinItems and MaxItems bound its length.
	Items    *Param
	MinItems *int `yaml:"min_items"`
	MaxItems *int `yaml:"max_items"`
	// Properties are the only keys an object may hold.
	Properties []Param
}

type Pricing struct {
	Source     string
	VerifiedAt string `yaml:"verified_at"`
	Currency   Currency
	Cost       []PriceLine `json:"-"`
	Price      []PriceLine
}

type PriceLine struct {
	Name        string
	AmountMicro Micro `yaml:"amount_micro"`
	When        *When
	Units       *Units
}

type When struct {
	Param string
	In    []string
}

type Units struct {
	Param    string
	Response string
	Free     int64
	Per      int64
}

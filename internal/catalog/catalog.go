// Package catalog loads provider definitions and validates and prices tool calls.
package catalog

import "time"

// Micro is an amount in millionths of a US dollar (1 USD = 1_000_000 micro-USD).
type Micro int64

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
)

type Provider struct {
	ID               string
	Name             string
	Homepage         string
	BaseURL          string `yaml:"base_url"`
	Auth             Auth   `json:"-"`
	DataRegion       Region `yaml:"data_region"`
	DataRegionSource string `yaml:"data_region_source"`
	Tools            []Tool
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
}

type Pricing struct {
	Source     string
	VerifiedAt string      `yaml:"verified_at"`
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

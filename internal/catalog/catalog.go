// Package catalog loads provider definitions and validates and prices tool calls.
package catalog

import (
	"time"

	"app/internal/money"
)

type AuthType string

const (
	AuthBearer AuthType = "bearer"
	AuthHeader AuthType = "header"
	AuthQuery  AuthType = "query"
	AuthBasic  AuthType = "basic"
	// AuthAccount is a bearer token from a person signing in to their own
	// account at the provider, such as GitHub. Nobody pastes a key.
	AuthAccount AuthType = "account"
)

type BasicSecret string

const (
	BasicPair     BasicSecret = "pair"
	BasicUsername BasicSecret = "username"
	BasicPassword BasicSecret = "password"
)

type Region string

const (
	RegionEU      Region = "eu"
	RegionUS      Region = "us"
	RegionGlobal  Region = "global"
	RegionUnknown Region = "unknown"
)

// Regions lists every data region.
func Regions() []Region {
	return []Region{RegionEU, RegionUS, RegionGlobal, RegionUnknown}
}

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

// Category is what a tool does, from a fixed list a customer can browse by.
// A provider's categories are the set of its tools' categories.
type Category string

const (
	CategorySearch            Category = "search"             // search the web or answer from web results
	CategoryScraping          Category = "scraping"           // fetch, render or extract a given URL or site
	CategoryScreenshots       Category = "screenshots"        // render a page to an image or PDF
	CategoryPeople            Category = "people"             // find or enrich people and their contact details
	CategoryEmailVerification Category = "email-verification" // check whether an email address is deliverable
	CategoryPhone             Category = "phone"              // look up, validate or message phone numbers
	CategoryCompanies         Category = "companies"          // company profiles, registries, tech stacks, job listings
	CategoryEcommerce         Category = "ecommerce"          // product, price and marketplace data
	CategorySocial            Category = "social"             // posts, profiles and metrics from social platforms
	CategoryFinance           Category = "finance"            // stock, crypto and financial market data
	CategoryLocation          Category = "location"           // places, local businesses, maps, IP lookup, weather
	CategoryCode              Category = "code"               // issues, pull requests and repositories
)

// Categories lists every category.
func Categories() []Category {
	return []Category{
		CategorySearch, CategoryScraping, CategoryScreenshots, CategoryPeople, CategoryEmailVerification,
		CategoryPhone, CategoryCompanies, CategoryEcommerce, CategorySocial, CategoryFinance, CategoryLocation,
		CategoryCode,
	}
}

// Label is the category's name as customers see it. Unknown values have none.
func (c Category) Label() string {
	switch c {
	case CategorySearch:
		return "Web search"
	case CategoryScraping:
		return "Scraping & crawling"
	case CategoryScreenshots:
		return "Screenshots"
	case CategoryPeople:
		return "People & contacts"
	case CategoryEmailVerification:
		return "Email verification"
	case CategoryPhone:
		return "Phone & messaging"
	case CategoryCompanies:
		return "Companies & jobs"
	case CategoryEcommerce:
		return "E-commerce"
	case CategorySocial:
		return "Social media"
	case CategoryFinance:
		return "Finance & markets"
	case CategoryLocation:
		return "Places, maps & IP"
	case CategoryCode:
		return "Code & issues"
	default:
		return ""
	}
}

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

// AddressKind says how an input names the site that a call goes to. Every such
// input of a tool with Exit has one, so that a key can be limited to some sites.
type AddressKind string

const (
	AddressPage   AddressKind = "page"   // a full http or https address
	AddressEmail  AddressKind = "email"  // an email address, whose site is its domain
	AddressDomain AddressKind = "domain" // a domain name alone
)

type Provider struct {
	ID               string
	Name             string
	Homepage         string
	KeyHint          string    `yaml:"key_hint" json:"key_hint,omitempty"`
	BaseURL          string    `yaml:"base_url"`
	Auth             Auth      `json:"-"`
	DataRegion       Region    `yaml:"data_region"`
	DataRegionSource string    `yaml:"data_region_source"`
	Approval         Approval  `json:"-"`
	KeyCheck         *KeyCheck `yaml:"key_check" json:"-"`
	// Access tells people what an app they sign in to lets their agents see.
	// Only providers with AuthAccount have it.
	Access string
	Tools  []Tool
}

// UsesAccount reports whether people sign in to the provider instead of saving a key.
func (p Provider) UsesAccount() bool { return p.Auth.Type == AuthAccount }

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
	Type   AuthType    `json:"-"`
	Name   string      `json:"-"`
	Secret BasicSecret `json:"-"`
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
	// Exit says a call could carry data to an outsider: the provider visits or
	// asks an address that the agent chooses, as a scraper or an email checker
	// does, or it sends or publishes something. It is also set when the provider's
	// documents don't rule that out. TestExits finds tools that need a decision.
	Exit    bool
	Headers map[string]string `yaml:"headers" json:"-"`
	Fixed   map[string]any    `yaml:"fixed" json:"-"`
	Params  []Param
	Example map[string]any
	Pricing Pricing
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
	// Address is set for a string that names a site. For a list it is set on Items.
	Address AddressKind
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
	Currency   money.Currency
	// Free is a tool the provider doesn't charge for. It has no lines, so that a
	// forgotten price is never served free by accident.
	Free  bool
	Cost  []PriceLine `json:"-"`
	Price []PriceLine
}

type PriceLine struct {
	Name string `json:"name"`
	// Pricing.Currency says which currency the amount is in.
	AmountMicro money.Micro `yaml:"amount_micro" json:"amount_micro"`
	When        *When       `json:"when,omitempty"`
	Units       *Units      `json:"units,omitempty"`
}

type When struct {
	Param string   `json:"param"`
	In    []string `json:"in"`
}

type Units struct {
	Param    string `json:"param"`
	Response string `json:"response"`
	Free     int64  `json:"free"`
	Per      int64  `json:"per"`
}

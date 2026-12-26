package catalog

import (
	"net/url"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"golang.org/x/net/idna"
	"golang.org/x/net/publicsuffix"
)

// SiteError says why a call can't be made with a key that is limited to some sites.
type SiteError struct {
	// Site isn't on the key's list. It is empty when no site could be read.
	Site string
	// Input is the one whose site can't be read. It is empty when the call names none.
	Input string
}

func (e *SiteError) Error() string { return "site not allowed" }

var (
	sitePattern = regexp.MustCompile(`^([a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?\.)+[a-z][a-z0-9-]{0,61}[a-z0-9]$`)
	// localPattern is what may stand before the @. Servers of old read "!" and "%" as directions to another one.
	localPattern = regexp.MustCompile(`^[A-Za-z0-9._+'&=~-]+$`)
	// schemePattern finds a text that starts like a full address, in any spelling that a program may accept.
	schemePattern = regexp.MustCompile(`^(?i)([a-z][a-z0-9+.-]*:[/\\]|https?:|[/\\]{2})`)
)

// Sites lists the sites that a call goes to. It returns a *SiteError when it
// isn't sure about one, or when there is none: the provider may read an unusual
// address in another way than we do, so only plain ones pass.
func (t Tool) Sites(args Args) ([]string, error) {
	var found siteList
	if err := found.object(t.Params, args.values); err != nil {
		return nil, err
	}
	if !found.named {
		return nil, &SiteError{}
	}
	return found.sites, nil
}

type siteList struct {
	sites []string
	// named says that an input marked as an address was used.
	named bool
}

func (l *siteList) object(params []Param, values map[string]any) error {
	for _, p := range params {
		if err := l.value(p, p.Name, values[p.Name]); err != nil {
			return err
		}
	}
	return nil
}

func (l *siteList) value(p Param, input string, value any) error {
	switch v := value.(type) {
	case []any:
		for _, item := range v {
			if err := l.value(*p.Items, input, item); err != nil {
				return err
			}
		}
	case map[string]any:
		return l.object(p.Properties, v)
	case string:
		if v == "" || p.Enum != nil {
			return nil
		}
		if p.Address == "" {
			return l.unmarked(input, v)
		}
		site, ok := p.Address.site(v)
		if !ok {
			return &SiteError{Input: input}
		}
		l.sites, l.named = append(l.sites, site), true
	}
	return nil
}

// unmarked reads an input that needn't hold a site, such as a company name, which
// a provider may also take as a domain. A full address has to be as clear as in
// an input marked for one. This is only a second net: the inputs that a provider
// documents as addresses have to be marked.
func (l *siteList) unmarked(input, s string) error {
	// Programs drop these, so they could hide an address: "ht\ttps://evil.com".
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if unicode.In(r, unicode.Cc, unicode.Cf) {
			return -1
		}
		return r
	}, s))
	site, ok := guessSite(s)
	if schemePattern.MatchString(s) {
		if site, ok = pageSite(s); !ok {
			return &SiteError{Input: input}
		}
	}
	if ok {
		l.sites = append(l.sites, site)
	}
	return nil
}

func (k AddressKind) site(s string) (string, bool) {
	switch k {
	case AddressPage:
		return pageSite(s)
	case AddressEmail:
		local, domain, _ := strings.Cut(s, "@")
		if !localPattern.MatchString(local) {
			return "", false
		}
		return plainSite(domain)
	case AddressDomain:
		return plainSite(s)
	default:
		return "", false
	}
}

// pageSite refuses everything before the first slash that programs disagree
// about, such as "example.com\@evil.com" and "example.com#@evil.com".
func pageSite(s string) (string, bool) {
	scheme, rest, _ := strings.Cut(s, "://")
	if !strings.EqualFold(scheme, "http") && !strings.EqualFold(scheme, "https") {
		return "", false
	}
	host, _, _ := strings.Cut(rest, "/")
	if strings.Contains(host, "@") {
		return "", false
	}
	u, err := url.Parse(s)
	if err != nil {
		return "", false
	}
	return plainSite(u.Hostname())
}

// plainSite reads a site in a call. It must be written in ASCII, because
// programs turn some other letters into different names: "straße.de" is
// "xn--strae-oqa.de" for some and "strasse.de" for others.
func plainSite(s string) (string, bool) {
	if strings.ContainsFunc(s, func(r rune) bool { return r > unicode.MaxASCII }) {
		return "", false
	}
	return ReadSite(s)
}

// ReadSite returns a domain name in its one spelling: lowercase, and with other
// alphabets as "xn--". It is false for anything else, such as an IP address.
func ReadSite(s string) (string, bool) {
	if len(s) > 1000 {
		return "", false
	}
	site, err := idna.Lookup.ToASCII(strings.TrimSuffix(s, "."))
	return site, err == nil && len(site) <= 253 && sitePattern.MatchString(site)
}

// SharedSite says that anyone can get a name under this one, as with "co.uk" and "github.io".
func SharedSite(site string) bool {
	suffix, _ := publicsuffix.PublicSuffix(site)
	return suffix == site
}

// Covers says that a listed site includes this one: they are the same, or this
// one is under it. "amazonaws.com" doesn't include "ann.s3.amazonaws.com",
// because anyone can get a name under "s3.amazonaws.com".
func Covers(listed, site string) bool {
	suffix, _ := publicsuffix.PublicSuffix(site)
	return site == listed || strings.HasSuffix(site, "."+listed) && len(listed) > len(suffix)
}

// guessSite finds a site in a text that needn't hold one. It is false for a name
// such as "J.Smith", because nobody can register that.
func guessSite(s string) (string, bool) {
	if strings.ContainsFunc(s, unicode.IsSpace) {
		return "", false
	}
	if end := strings.IndexAny(s, `/\?#`); end >= 0 {
		s = s[:end]
	}
	s = s[strings.LastIndex(s, "@")+1:]
	s, _, _ = strings.Cut(s, ":")
	site, ok := ReadSite(s)
	suffix, icann := publicsuffix.PublicSuffix(site)
	return site, ok && (icann || strings.Contains(suffix, "."))
}

// namesSite reports whether a parameter, or one inside it, is marked as an address.
func namesSite(p Param) bool {
	return p.Address != "" || p.Items != nil && namesSite(*p.Items) || slices.ContainsFunc(p.Properties, namesSite)
}

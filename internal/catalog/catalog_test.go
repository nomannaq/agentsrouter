package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"app/internal/money"
)

func embedded(t *testing.T) *Catalog {
	t.Helper()
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	return c
}

func TestCatalog(t *testing.T) {
	c := embedded(t)
	tools := c.Tools()
	if !slices.IsSortedFunc(tools, func(a, b Tool) int { return strings.Compare(a.ProviderID, b.ProviderID) }) {
		t.Fatal("unexpected catalog order")
	}
	i := slices.IndexFunc(tools, func(t Tool) bool { return t.ProviderID == "exa" && t.ID == "search" })
	if _, _, ok := c.Tool("exa", "other"); ok {
		t.Fatal("found missing tool")
	}
	p, tool, ok := c.Tool("exa", "search")
	if !ok {
		t.Fatal("missing exa")
	}
	data, err := json.Marshal(p)
	if err != nil {
		t.Fatal(err)
	}
	s := strings.ToLower(string(data))
	if strings.Contains(s, `"cost"`) || strings.Contains(s, `"auth"`) || strings.Contains(s, "bearer") || !strings.Contains(s, `"price"`) {
		t.Fatal("unexpected pricing or auth visibility")
	}
	tools[i].Params[1].Enum[0] = "changed"
	tool.Pricing.Price[0].When.In[0] = "changed"
	*p.Tools[0].Params[2].Max = 0
	_, again, _ := c.Tool("exa", "search")
	if again.Params[1].Enum[0] != "auto" || again.Pricing.Price[0].When.In[0] != "auto" || *again.Params[2].Max != 25 {
		t.Fatal("catalog mutated")
	}
}

func TestApprovalKeyModes(t *testing.T) {
	for _, tc := range []struct {
		name      string
		byok      BYOK
		resale    Resale
		own, ours bool
	}{
		{"defaults", BYOKUnknown, ResaleNone, false, false},
		{"denied with terms", BYOKDenied, ResaleTerms, false, true},
		{"allowed with agreement", BYOKAllowed, ResaleAgreement, true, true},
		{"invalid", BYOK("other"), Resale("other"), false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			p := Provider{Approval: Approval{BYOK: tc.byok, Resale: tc.resale}}
			if got := p.OwnKeyAllowed(); got != tc.own {
				t.Errorf("OwnKeyAllowed() = %t, want %t", got, tc.own)
			}
			if got := p.OurKeyAllowed(); got != tc.ours {
				t.Errorf("OurKeyAllowed() = %t, want %t", got, tc.ours)
			}
		})
	}
}

func TestApprovals(t *testing.T) {
	got := map[string]Approval{}
	for id, p := range embedded(t).providers {
		if p.OwnKeyAllowed() || p.OurKeyAllowed() || p.Approval.BYOK == BYOKDenied {
			got[id] = p.Approval
		}
	}

	// Approving a provider is a reviewed decision: change this list in the same PR as the YAML.
	want := map[string]Approval{
		"aiark":            {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.ai-ark.com/page/mcp", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"airscale":         {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.airscale.io/usecases/quick-beginner-guide", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"backyard":         {BYOK: BYOKDenied, BYOKEvidence: "https://trajectdata.com/traject-data-terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"bluecart":         {BYOK: BYOKDenied, BYOKEvidence: "https://trajectdata.com/traject-data-terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"contextdev":       {BYOK: BYOKDenied, BYOKEvidence: "https://www.context.dev/term", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"coresignal":       {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.coresignal.com/self-service/account-management/authentication-and-api-keys", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"countdown":        {BYOK: BYOKDenied, BYOKEvidence: "https://trajectdata.com/traject-data-terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"emailable":        {BYOK: BYOKAllowed, BYOKEvidence: "https://emailable.com/integrations/databar/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"enrichlayer":      {BYOK: BYOKAllowed, BYOKEvidence: "https://enrichlayer.com/integrations/clay-setup", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"exa":              {BYOK: BYOKAllowed, BYOKEvidence: "https://exa.ai/docs/get-started/exa-mcp", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"findymail":        {BYOK: BYOKDenied, BYOKEvidence: "https://www.findymail.com/acceptable-use-policy/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"github":           {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.github.com/en/site-policy/github-terms/github-terms-of-service#h-api-terms", Resale: ResaleNone, ReviewedAt: "2026-12-23"},
		"hlrlookup":        {BYOK: BYOKDenied, BYOKEvidence: "https://www.hlr-lookups.com/en/terms-of-service", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"hunter":           {BYOK: BYOKAllowed, BYOKEvidence: "https://hunter.io/terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"icypeas":          {BYOK: BYOKAllowed, BYOKEvidence: "https://api-doc.icypeas.com/authentication", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"implisense":       {BYOK: BYOKDenied, BYOKEvidence: "https://app.implisense.com/de/agb", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"ipregistry":       {BYOK: BYOKDenied, BYOKEvidence: "https://ipregistry.co/terms", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"keenable":         {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.keenable.ai/integrations/tavus", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"mailboxvalidator": {BYOK: BYOKAllowed, BYOKEvidence: "https://www.mailboxvalidator.com/resources/articles/automate-mailing-list-cleaning-with-mailboxvalidator-zapier/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"mailercheck":      {BYOK: BYOKAllowed, BYOKEvidence: "https://www.mailercheck.com/help/integrations/zapier", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"millionverifier":  {BYOK: BYOKAllowed, BYOKEvidence: "https://help.millionverifier.com/integrations/how-to-verify-emails-with-millionverifier-in-clay", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"numlookupapi":     {BYOK: BYOKAllowed, BYOKEvidence: "https://numlookupapi.com/docs/mcp/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"octen":            {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.octen.ai/integrations/claude", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"outscraper":       {BYOK: BYOKAllowed, BYOKEvidence: "https://outscraper.com/how-to-install-outscrapers-official-n8n-node/", Resale: ResaleNone, ReviewedAt: "2026-12-22"},
		"olostep":          {BYOK: BYOKDenied, BYOKEvidence: "https://www.olostep.com/terms", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"pdl":              {BYOK: BYOKDenied, BYOKEvidence: "https://privacy.peopledatalabs.com/policies?name=services-subscription-agreement", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"perplexity":       {BYOK: BYOKDenied, BYOKEvidence: "https://www.perplexity.ai/en-GB/hub/legal/perplexity-api-terms-of-service", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"rainforest":       {BYOK: BYOKDenied, BYOKEvidence: "https://trajectdata.com/traject-data-terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"scaleserp":        {BYOK: BYOKDenied, BYOKEvidence: "https://trajectdata.com/traject-data-terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"scrapecreators":   {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.scrapecreators.com/integrations/n8n/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"scrapedo":         {BYOK: BYOKAllowed, BYOKEvidence: "https://scrape.do/documentation/integrations/salesforce/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"scrapegraphai":    {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.scrapegraphai.com/integrations/n8n", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"scrapingant":      {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.scrapingant.com/api-key-security", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"scrapingdog":      {BYOK: BYOKAllowed, BYOKEvidence: "https://www.scrapingdog.com/sdks/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"search1api":       {BYOK: BYOKAllowed, BYOKEvidence: "https://s1.dev/integrations/n8n", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"serpapi":          {BYOK: BYOKAllowed, BYOKEvidence: "https://serpapi.com/integrations/n8n", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"serply":           {BYOK: BYOKAllowed, BYOKEvidence: "https://www.serply.io/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"skrapp":           {BYOK: BYOKDenied, BYOKEvidence: "https://support.skrapp.io/hc/en-us/articles/360019083777-Email-Finder-API", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"sociavault":       {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.sociavault.com/mcp-server", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"theirstack":       {BYOK: BYOKDenied, BYOKEvidence: "https://theirstack.com/en/docs/legal/terms-and-conditions", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"tinyfish":         {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.tinyfish.ai/integrations/n8n", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"trestle":          {BYOK: BYOKAllowed, BYOKEvidence: "https://trestleiq.com/zapier-partner/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"valueserp":        {BYOK: BYOKDenied, BYOKEvidence: "https://trajectdata.com/traject-data-terms-of-service/", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"valyu":            {BYOK: BYOKAllowed, BYOKEvidence: "https://docs.valyu.ai/integrations/n8n", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"webscrapingapi":   {BYOK: BYOKDenied, BYOKEvidence: "https://www.webscrapingapi.com/legal/terms-of-service", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"x":                {BYOK: BYOKDenied, BYOKEvidence: "https://docs.x.com/developer-terms/agreement", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
		"yelp":             {BYOK: BYOKDenied, BYOKEvidence: "https://docs.developer.yelp.com/docs/places-authentication", Resale: ResaleNone, ReviewedAt: "2026-12-20"},
	}
	if maps.Equal(got, want) {
		return
	}

	ids := slices.Collect(maps.Keys(got))
	ids = slices.AppendSeq(ids, maps.Keys(want))
	slices.Sort(ids)
	for _, id := range slices.Compact(ids) {
		actual, found := got[id]
		expected, listed := want[id]
		switch {
		case !listed:
			t.Errorf("unexpected approval for provider %q", id)
		case !found:
			t.Errorf("missing approval for provider %q", id)
		case actual != expected:
			t.Errorf("approval differs for provider %q", id)
		}
	}
}

func parse(t *testing.T, tool Tool, raw string) Args {
	t.Helper()
	args, err := tool.ParseArgs([]byte(raw))
	if err != nil {
		t.Fatal(err)
	}
	return args
}

func response(provider string, n int) []byte {
	array := "[" + strings.TrimSuffix(strings.Repeat("{},", n), ",") + "]"
	if provider == "firecrawl" {
		return []byte(`{"data":{"web":` + array + "}}")
	}
	return []byte(`{"results":` + array + "}")
}

func TestCharges(t *testing.T) {
	c := embedded(t)
	// A nil body means the tool has no unit lines, so the response is never read.
	cases := []struct {
		provider, tool, args string
		body                 []byte
		max, actual          money.Micro
	}{
		{"serper", "search", `{"q":"q"}`, nil, 1000, 1000},
		{"serper", "news", `{"q":"q"}`, nil, 1000, 1000},
		{"serper", "places", `{"q":"q"}`, nil, 1000, 1000},
		{"serper", "images", `{"q":"q"}`, nil, 1000, 1000},
		{"serper", "images-100", `{"q":"q"}`, nil, 2000, 2000},
		{"outscraper", "google-maps-search", `{"query":"q","limit":50}`, []byte(`{"data":[[{},{}]]}`), 150000, 6000},
		{"outscraper", "google-maps-search", `{"query":"q"}`, []byte(`{"data":[[]]}`), 30000, 0},
		{"outscraper", "google-maps-search", `{"query":"q","limit":1}`, []byte(`{"data":[[{},{}]]}`), 3000, 3000},
		{"twilio", "lookup", `{"phone_number":"+12025550123","Fields":"line_type_intelligence"}`, nil, 8000, 8000},
		{"twilio", "lookup", `{"phone_number":"+12025550123","Fields":"caller_name"}`, nil, 10000, 10000},
		{"twilio", "lookup", `{"phone_number":"+12025550123","Fields":"line_status"}`, nil, 7000, 7000},
		{"twilio", "reassigned-number", `{"phone_number":"+12025550123","LastVerifiedDate":"20261201"}`, nil, 20000, 20000},
		{"exa", "search", `{"query":"q"}`, response("exa", 10), 7000, 7000},
		{"exa", "search", `{"query":"q","numResults":25}`, response("exa", 12), 22000, 9000},
		{"exa", "search", `{"query":"q","numResults":25}`, response("exa", 3), 22000, 7000},
		{"exa", "search", `{"query":"q","type":"lite"}`, response("exa", 10), 4000, 4000},
		{"exa", "search", `{"query":"q","numResults":12}`, response("exa", 30), 9000, 9000},
		{"tavily", "search", `{"query":"q"}`, nil, 8000, 8000},
		{"tavily", "search", `{"query":"q","search_depth":"advanced"}`, nil, 16000, 16000},
		{"firecrawl", "search", `{"query":"q","limit":10}`, response("firecrawl", 10), 10000, 10000},
		{"firecrawl", "search", `{"query":"q","limit":11}`, response("firecrawl", 11), 20000, 20000},
		{"firecrawl", "search", `{"query":"q","limit":25}`, response("firecrawl", 11), 30000, 20000},
		{"firecrawl", "search", `{"query":"q","limit":25}`, response("firecrawl", 0), 30000, 0},
		{"scrapingbee", "scrape", `{"url":"https://example.com"}`, nil, 950, 950},
		{"scrapingbee", "google-search", `{"search":"q","page":3}`, nil, 1900, 1900},
		{"scraperapi", "scrape", `{"url":"https://example.com","output_format":"text"}`, nil, 490, 490},
		{"zenrows", "scrape", `{"url":"https://example.com"}`, nil, 423, 423},
		{"linkup", "search", `{"q":"q"}`, nil, 5000, 5000},
		{"linkup", "search", `{"q":"q","depth":"deep"}`, nil, 50000, 50000},
		{"linkup", "answer", `{"q":"q"}`, nil, 6000, 6000},
		{"linkup", "answer", `{"q":"q","depth":"deep"}`, nil, 55000, 55000},
		{"linkup", "fetch", `{"url":"https://example.com"}`, nil, 1000, 1000},
		{"linkup", "fetch", `{"url":"https://example.com","mode":"pro"}`, nil, 5000, 5000},
		{"perplexity", "search", `{"query":"q","max_results":20}`, nil, 5000, 5000},
		{"perplexity", "search", `{"query":"q","search_type":"fast"}`, nil, 1000, 1000},
		{"anymailfinder", "company-emails", `{"domain":"example.com"}`, nil, 65000, 65000},
		{"brave", "news-search", `{"q":"q"}`, nil, 5000, 5000},
		{"brave", "video-search", `{"q":"q"}`, nil, 5000, 5000},
		{"brave", "spellcheck", `{"q":"q"}`, nil, 500, 500},
		{"coingecko", "markets", `{"vs_currency":"usd","per_page":250}`, nil, 350, 350},
		{"findymail", "email-from-linkedin", `{"linkedin_url":"https://www.linkedin.com/in/x"}`, nil, 19800, 19800},
		{"findymail", "company", `{"domain":"example.com"}`, nil, 19800, 19800},
		{"x", "post", `{"id":"20"}`, nil, 5000, 5000},
		{"x", "user", `{"id":"12"}`, nil, 10000, 10000},
		{"x", "user-by-username", `{"username":"a"}`, nil, 10000, 10000},
		{"x", "search-recent", `{"query":"q"}`, []byte(`{"data":[{},{},{}]}`), 50000, 15000},
		{"x", "search-recent", `{"query":"q","max_results":100}`, []byte(`{"data":[]}`), 500000, 0},
		{"x", "user-posts", `{"id":"1","max_results":5}`, []byte(`{"data":[{},{},{},{},{},{}]}`), 25000, 25000},
		{"scrapecreators", "tiktok-profile", `{"handle":"a"}`, nil, 1880, 1880},
		{"scrapecreators", "instagram-profile", `{"handle":"a"}`, nil, 1880, 1880},
		{"scrapecreators", "youtube-video", `{"url":"https://youtu.be/a"}`, nil, 1880, 1880},
		{"sociavault", "tiktok-profile", `{"handle":"a"}`, nil, 4834, 4834},
		{"sociavault", "instagram-profile", `{"handle":"a"}`, nil, 4834, 4834},
		{"sociavault", "youtube-channel", `{"handle":"a"}`, nil, 4834, 4834},
		{"sociavault", "google-search", `{"query":"q","page":11}`, nil, 4834, 4834},
		{"leadmagic", "email-finder", `{"full_name":"a b","domain":"example.com"}`, nil, 19800, 19800},
		{"leadmagic", "email-validation", `{"email":"a@example.com"}`, nil, 4950, 4950},
		{"enrichlayer", "person-lookup", `{"company_domain":"example.com","first_name":"a"}`, nil, 200000, 200000},
		{"enrichlayer", "person-lookup", `{"company_domain":"example.com","first_name":"a","enrich_profile":"enrich"}`, nil, 300000, 300000},
		{"datagma", "find-email", `{"fullName":"a b"}`, nil, 16334, 16334},
		{"datagma", "enrich", `{"data":"a@example.com"}`, nil, 32668, 32668},
		{"exa", "answer", `{"query":"q"}`, nil, 5000, 5000},
		{"tavily", "extract", `{"urls":["a"]}`, response("tavily", 1), 8000, 8000},
		{"tavily", "extract", `{"urls":["a","b","c","d","e","f"],"extract_depth":"advanced"}`, response("tavily", 5), 32000, 16000},
		{"tavily", "extract", `{"urls":["a"]}`, response("tavily", 0), 8000, 0},
		{"firecrawl", "map", `{"url":"https://example.com"}`, nil, 5000, 5000},
		{"valyu", "search", `{"query":"q"}`, response("valyu", 3), 3125, 1875},
		{"valyu", "contents", `{"urls":["a","b"]}`, response("valyu", 2), 2500, 2500},
		{"tinyfish", "search", `{"query":"q","page":10}`, nil, 5000, 5000},
		{"keenable", "search", `{"query":"q","max_results":50}`, nil, 4000, 4000},
		{"octen", "search", `{"query":"q","count":100}`, nil, 1000, 1000},
		{"scrapingdog", "scrape", `{"url":"https://example.com"}`, nil, 200, 200},
		{"scrapingdog", "scrape", `{"url":"https://example.com","dynamic":"true"}`, nil, 1000, 1000},
		{"decodo", "scrape", `{"url":"https://example.com"}`, nil, 1000, 1000},
		{"decodo", "scrape", `{"url":"https://example.com","proxy_pool":"standard"}`, nil, 500, 500},
		{"searchapi", "google-search", `{"q":"q"}`, nil, 4000, 4000},
		{"valueserp", "google-search", `{"q":"q","page":3}`, nil, 2500, 2500},
		{"scaleserp", "google-search", `{"q":"q"}`, nil, 23000, 23000},
		{"search1api", "search", `{"query":"q","max_results":10}`, nil, 1000, 1000},
		{"trestle", "phone-validation", `{"phone":"+1"}`, nil, 15000, 15000},
		{"trestle", "real-contact", `{"name":"a","phone":"+1"}`, nil, 30000, 30000},
		{"trestle", "reverse-phone", `{"phone":"+1"}`, nil, 70000, 70000},
		{"airscale", "email-finder", `{"linkedin_profile_url":"a"}`, nil, 24500, 24500},
		{"aiark", "export-person", `{"url":"a"}`, nil, 3650, 3650},
		{"aiark", "mobile-phone", `{"linkedin":"a"}`, nil, 18250, 18250},
		{"hirebase", "job-search", `{"job_titles":["a"]}`, []byte(`{"jobs":[{},{},{}]}`), 50000, 15000},
		{"hirebase", "job-search", `{"limit":100}`, []byte(`{"jobs":[]}`), 500000, 0},
		{"emailable", "verify", `{"email":"a@b.c"}`, nil, 7600, 7600},
		{"reoon", "verify", `{"email":"a@b.c","mode":"power"}`, nil, 1190, 1190},
		{"mailboxvalidator", "verify", `{"email":"a@b.c"}`, nil, 19950, 19950},
		{"telnyx", "number-lookup", `{"phone_number":"+1","type":"caller-name"}`, nil, 3000, 3000},
		{"telnyx", "number-lookup", `{"phone_number":"+1","type":"enhanced-caller-name"}`, nil, 20000, 20000},
		{"telnyx", "number-lookup", `{"phone_number":"+1","type":"caller-identity"}`, nil, 44000, 44000},
		{"mapbox", "forward-geocode", `{"q":"Berlin","limit":10}`, nil, 750, 750},
		{"scrapedo", "scrape", `{"url":"https://example.com"}`, nil, 116, 116},
		{"scrapingant", "scrape", `{"url":"https://example.com"}`, nil, 1900, 1900},
		{"serpapi", "google-news", `{"q":"q"}`, nil, 25000, 25000},
		{"serpapi", "google-maps", `{"q":"q"}`, nil, 25000, 25000},
		{"serpapi", "bing-search", `{"q":"q"}`, nil, 25000, 25000},
		{"serpapi", "google-scholar", `{"q":"q","num":20}`, nil, 25000, 25000},
		{"serpapi", "youtube-search", `{"search_query":"q"}`, nil, 25000, 25000},
		{"kagi", "search", `{"query":"q","limit":1024}`, nil, 12000, 12000},
		{"diffbot", "analyze", `{"url":"https://example.com"}`, nil, 1196, 1196},
		{"screenshotone", "screenshot", `{"url":"https://example.com","full_page":true}`, nil, 8500, 8500},
		{"apiflash", "screenshot", `{"url":"https://example.com"}`, nil, 7000, 7000},
		{"skrapp", "email-finder", `{"fullName":"a b","domain":"example.com"}`, nil, 5240, 5240},
		{"bouncer", "domain-verification", `{"domain":"example.com"}`, nil, 8000, 8000},
		{"bouncer", "email-verification", `{"email":"ada@example.com"}`, nil, 8000, 8000},
		{"kvk", "branch-lookup", `{"vestigingsnummer":"000015063097"}`, nil, 20000, 20000},
		{"kvk", "company-branches", `{"kvkNummer":"59581883"}`, nil, 20000, 20000},
		{"kvk", "company-lookup", `{"kvkNummer":"59581883"}`, nil, 20000, 20000},
		{"kvk", "company-names", `{"kvkNummer":"59581883"}`, nil, 20000, 20000},
		{"kvk", "company-owner", `{"kvkNummer":"59581883"}`, nil, 20000, 20000},
		{"kvk", "main-branch", `{"kvkNummer":"59581883"}`, nil, 20000, 20000},
		{"millionverifier", "email-verification", `{"email":"ada@example.com"}`, nil, 3900, 3900},
		{"northdata", "advanced-search", `{"keywords":"Software","limit":5}`, []byte(`{"results":[{},{}]}`), 500000, 200000},
		{"northdata", "company-lookup", `{"name":"North Data GmbH","address":"Hamburg"}`, nil, 100000, 100000},
		{"northdata", "company-publications", `{"name":"North Data GmbH","address":"Hamburg"}`, nil, 100000, 100000},
		{"northdata", "person-lookup", `{"personId":"12345"}`, nil, 100000, 100000},
		{"northdata", "person-publications", `{"personId":"12345"}`, nil, 100000, 100000},
		{"northdata", "publication-lookup", `{"id":"publication-id"}`, nil, 100000, 100000},
		{"northdata", "search", `{"query":"North Data","limit":5}`, []byte(`{"results":[{},{}]}`), 500000, 200000},
		{"numlookupapi", "phone-validation", `{"number":"+12025550123"}`, nil, 3000, 3000},
		{"societeinfo", "bodacc-notices", `{"registration_number":"342376332"}`, nil, 250000, 250000},
		{"societeinfo", "company-contacts", `{"registration_number":"342376332","contact_max":5}`, []byte(`{"contacts":[{},{}]}`), 1250000, 500000},
		{"societeinfo", "company-enrich", `{"name":"Smart Data","postal_code":"92200"}`, nil, 250000, 250000},
		{"societeinfo", "company-events", `{"registration_number":"342376332"}`, nil, 250000, 250000},
		{"societeinfo", "company-lookup", `{"registration_number":"342376332"}`, nil, 250000, 250000},
		{"societeinfo", "contact-enrich", `{"first_name":"Camille","last_name":"Martin","domain_name":"example.com"}`, nil, 250000, 250000},
		{"societeinfo", "financial-statements", `{"registration_number":"342376332","statement":"ANALYTICS"}`, nil, 250000, 250000},
		{"societeinfo", "search", `{"query":"software","limit":5}`, nil, 250000, 250000},
		{"societeinfo", "search-by-contact-role", `{"contact_role_query":"directeur financier"}`, nil, 250000, 250000},
		{"societeinfo", "search-by-officer", `{"contact_first_name":"Camille","contact_last_name":"Martin"}`, nil, 250000, 250000},
		{"captaindata", "person-lookup", `{"full_name":"Jane Doe","company_name":"Example"}`, nil, 119980, 119980},
		{"captaindata", "person-enrich", `{"li_profile_url":"https://www.linkedin.com/in/janedoe/"}`, nil, 59990, 59990},
		{"captaindata", "company-by-domain", `{"domain":"example.com"}`, nil, 119980, 119980},
		{"captaindata", "company-by-name", `{"company_name":"Example"}`, nil, 119980, 119980},
		{"captaindata", "company-enrich", `{"li_company_url":"https://www.linkedin.com/company/example/"}`, nil, 59990, 59990},
		{"openweather", "weather-alert", `{"alert_id":"8B46C632-DCA7-44D7-8BDF-02445621BAFF"}`, nil, 1500, 1500},
		{"coresignal", "job", `{"job_id":"1234567"}`, nil, 19600, 19600},
		{"tavily", "map", `{"url":"https://example.com","limit":25}`, response("tavily", 11), 24000, 16000},
		{"tavily", "map", `{"url":"https://example.com"}`, response("tavily", 0), 40000, 0},
		{"backyard", "product", `{"item_id":"317061059"}`, nil, 46000, 46000},
		{"backyard", "search", `{"search_term":"lawn mower"}`, nil, 46000, 46000},
		{"backyard", "reviews", `{"item_id":"317061059"}`, nil, 46000, 46000},
		{"backyard", "category", `{"category_id":"n-5yc1vzbm92"}`, nil, 46000, 46000},
		{"backyard", "questions", `{"item_id":"317061059"}`, nil, 46000, 46000},
		{"bluecart", "product", `{"item_id":"782866746"}`, nil, 36000, 36000},
		{"bluecart", "product-ca", `{"item_id":"782866746","store_id":"1050"}`, nil, 36000, 36000},
		{"bluecart", "search", `{"search_term":"highlighter pens"}`, nil, 36000, 36000},
		{"bluecart", "reviews", `{"item_id":"782866746"}`, nil, 36000, 36000},
		{"bluecart", "autocomplete", `{"search_term":"memory"}`, nil, 36000, 36000},
		{"bluecart", "category", `{"category_id":"5f9bb75e8bee926724ada8f8c0dae926912e15a2"}`, nil, 36000, 36000},
		{"bluecart", "seller-profile", `{"seller_id":"10087"}`, nil, 36000, 36000},
		{"countdown", "product", `{"epid":"233599133856"}`, nil, 36000, 36000},
		{"countdown", "search", `{"search_term":"memory cards"}`, nil, 36000, 36000},
		{"countdown", "reviews", `{"epid":"233599133856"}`, nil, 36000, 36000},
		{"countdown", "autocomplete", `{"search_term":"memory"}`, nil, 36000, 36000},
		{"countdown", "seller-profile", `{"seller_name":"ebay"}`, nil, 36000, 36000},
		{"countdown", "seller-feedback", `{"seller_name":"ebay"}`, nil, 36000, 36000},
		{"rainforest", "product", `{"asin":"B073JYC4XM"}`, nil, 46000, 46000},
		{"rainforest", "search", `{"search_term":"memory cards"}`, nil, 46000, 46000},
		{"rainforest", "offers", `{"asin":"B073JYC4XM"}`, nil, 46000, 46000},
		{"rainforest", "stock-estimate", `{"asin":"B073JYC4XM"}`, nil, 184000, 184000},
		{"rainforest", "bestsellers", `{"category_id":"516866"}`, nil, 46000, 46000},
		{"rainforest", "category", `{"category_id":"172282"}`, nil, 46000, 46000},
		{"rainforest", "also-bought", `{"asin":"B073JYC4XM"}`, nil, 46000, 46000},
		{"rainforest", "seller-profile", `{"seller_id":"A2SITDWYE2UYD"}`, nil, 46000, 46000},
		{"rainforest", "seller-feedback", `{"seller_id":"A2SITDWYE2UYD"}`, nil, 46000, 46000},
		{"rainforest", "seller-products", `{"seller_id":"A2SITDWYE2UYD"}`, nil, 46000, 46000},
		{"rainforest", "reviewer-profile", `{"reviewer_id":"AHBEI6Q4F4WHRIFK5CWQMRVPOQMA"}`, nil, 46000, 46000},
		{"rainforest", "autocomplete", `{"search_term":"memory"}`, nil, 46000, 46000},
		{"rainforest", "author", `{"asin":"B000APVZ7W"}`, nil, 46000, 46000},
		{"rainforest", "brand-store", `{"store_id":"70F3122D-4966-4242-A8A6-871C8D7E6F8B"}`, nil, 46000, 46000},
		{"rainforest", "charts", `{"url":"https://www.amazon.com/charts"}`, nil, 46000, 46000},
		{"rainforest", "gtin-from-asin", `{"asin":"B073JYC4XM"}`, nil, 46000, 46000},
		{"rainforest", "deals", `{}`, nil, 46000, 46000},
		{"yelp", "search", `{"location":"San Francisco","term":"delis"}`, nil, 14130, 14130},
		{"yelp", "phone-search", `{"phone":"+14155550123"}`, nil, 14130, 14130},
		{"yelp", "business-match", `{"name":"Molinari Delicatessen","address1":"373 Columbus Ave","city":"San Francisco","state":"CA","country":"US"}`, nil, 14130, 14130},
		{"yelp", "business-details", `{"business_id_or_alias":"molinari-delicatessen-san-francisco"}`, nil, 14130, 14130},
		{"yelp", "delivery-search", `{"location":"San Francisco","term":"pizza"}`, nil, 14130, 14130},
		{"yelp", "reviews", `{"business_id_or_alias":"molinari-delicatessen-san-francisco"}`, nil, 14130, 14130},
		{"yelp", "review-highlights", `{"business_id_or_alias":"molinari-delicatessen-san-francisco"}`, nil, 14130, 14130},
		{"yelp", "event-search", `{"location":"San Francisco"}`, nil, 14130, 14130},
		{"yelp", "event-details", `{"event_id":"san-francisco-sample-event"}`, nil, 14130, 14130},
		{"yelp", "featured-event", `{"location":"San Francisco"}`, nil, 14130, 14130},
		{"yelp", "categories", `{"locale":"en_US"}`, nil, 14130, 14130},
		{"yelp", "category-details", `{"alias":"delis"}`, nil, 14130, 14130},
		{"yelp", "autocomplete", `{"text":"del"}`, nil, 14130, 14130},
		{"mailercheck", "verify", `{"email":"jane@example.com"}`, nil, 10000, 10000},
		{"ipregistry", "lookup", `{"ip":"66.165.2.7"}`, nil, 667, 667},
		{"hasdata", "google-search", `{"q":"EU AI Act"}`, nil, 2450, 2450},
		{"handelsregister", "search-organizations", `{"q":"Fusionbase"}`, nil, 8625, 8625},
		{"handelsregister", "fetch-organization", `{"q":"Ansbach HRB 6089"}`, nil, 43125, 43125},
		{"serply", "google-search", `{"q":"EU AI Act"}`, nil, 2000, 2000},
		{"webscrapingapi", "scrape", `{"url":"https://example.com"}`, nil, 2715, 2715},
		{"implisense", "search", `{"query":"Siemens"}`, nil, 98000, 98000},
		{"implisense", "company", `{"id":"x"}`, nil, 98000, 98000},
		{"octen", "broad-search", `{"query":"q"}`, []byte(`{"data":{"search_results":[{},{}]}}`), 5000, 2000},
		{"you", "search", `{"query":"q","count":100}`, nil, 5000, 5000},
		{"serpapi", "google-search", `{"q":"q"}`, nil, 25000, 25000},
		{"brave", "web-search", `{"q":"q"}`, nil, 5000, 5000},
		{"brave", "image-search", `{"q":"q","count":200}`, nil, 5000, 5000},
		{"brave", "suggest", `{"q":"q"}`, nil, 500, 500},
		{"olostep", "search", `{"query":"q"}`, nil, 24000, 24000},
		{"olostep", "answer", `{"task":"q"}`, nil, 32000, 32000},
		{"olostep", "map", `{"url":"https://example.com"}`, nil, 1600, 1600},
		{"scrapegraphai", "extract", `{"url":"https://example.com","prompt":"p"}`, nil, 10000, 10000},
		{"scrapegraphai", "search", `{"query":"q","numResults":5}`, response("scrapegraphai", 3), 20000, 12000},
		{"scrapegraphai", "search", `{"query":"q"}`, response("scrapegraphai", 9), 12000, 12000},
		{"findymail", "email-finder", `{"name":"Jane Doe","domain":"example.com"}`, nil, 19800, 19800},
		{"findymail", "phone-finder", `{"linkedin_url":"https://www.linkedin.com/in/x"}`, nil, 198000, 198000},
		{"icypeas", "profile", `{"url":"https://www.linkedin.com/in/x"}`, nil, 28500, 28500},
		{"pdl", "person-enrich", `{"email":"a@example.com"}`, nil, 280000, 280000},
		{"pdl", "company-enrich", `{"website":"example.com"}`, nil, 100000, 100000},
		{"pdl", "person-search", `{"sql":"s","size":10}`, []byte(`{"data":[{},{},{}]}`), 2800000, 840000},
		{"pdl", "company-search", `{"sql":"s"}`, []byte(`{"data":[{},{}]}`), 100000, 100000},
		{"hunter", "domain-search", `{"domain":"example.com"}`, []byte(`{"data":{"emails":[{},{},{}]}}`), 245000, 73500},
		{"hunter", "email-finder", `{"domain":"example.com","full_name":"Jane Doe"}`, nil, 24500, 24500},
		{"hunter", "email-verifier", `{"email":"a@example.com"}`, nil, 12250, 12250},
		{"anymailfinder", "person-email", `{"domain":"example.com","full_name":"Jane Doe"}`, nil, 65000, 65000},
		{"anymailfinder", "decision-maker", `{"decision_maker_category":["ceo","sales"],"domain":"example.com"}`, nil, 130000, 130000},
		{"anymailfinder", "verify-email", `{"email":"a@example.com"}`, nil, 13000, 13000},
		{"parallel", "search", `{"search_queries":["q"]}`, nil, 5000, 5000},
		{"parallel", "search", `{"search_queries":["q"],"mode":"fast"}`, nil, 1000, 1000},
		{"parallel", "extract", `{"urls":["https://a.example","https://b.example","https://c.example"]}`, response("parallel", 2), 3000, 2000},
		{"parallel", "extract", `{"urls":["https://a.example"],"mode":"advanced"}`, response("parallel", 5), 5000, 5000},
		{"parallel-eu", "search", `{"search_queries":["q"]}`, nil, 5000, 5000},
		{"parallel-eu", "extract", `{"urls":["https://a.example","https://b.example"]}`, response("parallel-eu", 2), 2000, 2000},
		{"olostep", "scrape", `{"url_to_scrape":"https://example.com","formats":["html","text"]}`, nil, 1600, 1600},
		{"scrapegraphai", "scrape", `{"url":"https://example.com"}`, nil, 2000, 2000},
		{"zerobounce", "validate", `{"email":"a@example.com"}`, nil, 19500, 19500},
		{"zerobounce-eu", "validate", `{"email":"a@example.com","timeout":60}`, nil, 19500, 19500},
		{"hlrlookup", "hlr", `{"msisdn":"+491788773000"}`, nil, 10000, 10000},
		{"hlrlookup", "mnp", `{"msisdn":"+491788773000"}`, nil, 5000, 5000},
		{"hlrlookup", "number-type", `{"number":"+4989702626"}`, nil, 2500, 2500},
		{"coingecko", "simple-price", `{"ids":"bitcoin","vs_currencies":"usd"}`, nil, 350, 350},
		{"coingecko", "market-chart", `{"id":"bitcoin","vs_currency":"usd","days":"max"}`, nil, 350, 350},
		{"financialdatasets", "prices", `{"ticker":"AAPL","interval":"day","start_date":"2026-01-02","end_date":"2026-01-31"}`, nil, 20000, 20000},
		{"financialdatasets", "income-statements", `{"ticker":"AAPL","period":"ttm","limit":10}`, nil, 20000, 20000},
		{"contextdev", "brand", `{"type":"by_domain","domain":"example.com"}`, nil, 15000, 15000},
		{"companyenrich", "company", `{"domain":"example.com"}`, nil, 9800, 9800},
		{"companyenrich", "company-search", `{"semantic":"s","pageSize":5}`, []byte(`{"items":[]}`), 98000, 19600},
		{"companyenrich", "company-search", `{"semantic":"s","pageSize":5}`, []byte(`{"items":[{},{},{}]}`), 98000, 58800},
		{"companyenrich", "similar-companies", `{"lookalike":{"domains":["example.com"]}}`, []byte(`{"items":[{},{}]}`), 490000, 98000},
		{"companyenrich", "people-search", `{"semantic":"s","pageSize":1}`, []byte(`{"items":[{}]}`), 19600, 19600},
		{"thecompaniesapi", "company", `{"domain":"example.com"}`, nil, 1900, 1900},
		{"coresignal", "company", `{"company_id":"google"}`, nil, 392000, 392000},
		{"coresignal", "employee", `{"employee_id":"janedoe"}`, nil, 392000, 392000},
		{"theirstack", "job-search", `{"posted_at_max_age_days":7,"job_title_or":["x"]}`, []byte(`{"data":[{},{},{}]}`), 316675, 38001},
		{"theirstack", "company-search", `{"limit":2}`, []byte(`{"data":[]}`), 76002, 0},
		{"theirstack", "technographics", `{"company_domain":"example.com"}`, nil, 38001, 38001},
	}
	tested := map[string]bool{}
	for _, tc := range cases {
		tested[tc.provider+"/"+tc.tool] = true
		t.Run(tc.provider+"/"+tc.tool+tc.args+string(tc.body), func(t *testing.T) {
			_, tool, ok := c.Tool(tc.provider, tc.tool)
			if !ok {
				t.Fatal("missing tool")
			}
			args := parse(t, tool, tc.args)
			bodies := [][]byte{tc.body}
			if tc.body == nil {
				bodies = [][]byte{nil, []byte("invalid")}
			}
			for _, lines := range [][]PriceLine{tool.Pricing.Price, tool.Pricing.Cost} {
				if got, err := MaxCharge(lines, args); err != nil || got != tc.max {
					t.Errorf("max = %d, %v, want %d", got, err, tc.max)
				}
				for _, body := range bodies {
					if got, err := ActualCharge(lines, args, body); err != nil || got != tc.actual {
						t.Errorf("actual = %d, %v, want %d", got, err, tc.actual)
					}
				}
			}
		})
	}
	// Every tool's prices are checked here, not just its schema.
	for _, tool := range c.Tools() {
		if tool.Pricing.Free {
			charge, err := tool.ExampleCharge()
			if err != nil || charge != 0 || tool.Pricing.Price == nil {
				t.Errorf("%s/%s: a free tool charges %d with price %v, %v", tool.ProviderID, tool.ID, charge, tool.Pricing.Price, err)
			}
			continue
		}
		if !tested[tool.ProviderID+"/"+tool.ID] {
			t.Errorf("%s/%s has no TestCharges row", tool.ProviderID, tool.ID)
		}
	}
}

func TestActualBound(t *testing.T) {
	c := embedded(t)
	for _, id := range []string{"exa", "firecrawl"} {
		_, tool, _ := c.Tool(id, "search")
		lines := tool.Pricing.Price
		limit := tool.Params[len(tool.Params)-1]
		for n := *limit.Min; n <= *limit.Max; n++ {
			args := parse(t, tool, fmt.Sprintf(`{"query":"q","%s":%d}`, limit.Name, n))
			reserved, err := MaxCharge(lines, args)
			if err != nil {
				t.Fatal(err)
			}
			for count := 0; count <= 110; count++ {
				actual, err := ActualCharge(lines, args, response(id, count))
				if err != nil || actual < 0 || actual > reserved {
					t.Fatalf("%s n=%d count=%d: %d vs %d, %v", id, n, count, actual, reserved, err)
				}
			}
		}
	}
}

func TestUnpriceable(t *testing.T) {
	_, tool, _ := embedded(t).Tool("firecrawl", "search")
	args := parse(t, tool, `{"query":"q"}`)
	for _, raw := range []string{"", "{", "{}", `{"data":{}}`, `{"data":{"web":null}}`, `{"data":{"web":{}}}`, `{"data":{"web":[]}} {}`} {
		if _, err := ActualCharge(tool.Pricing.Price, args, []byte(raw)); !errors.Is(err, ErrUnpriceable) {
			t.Errorf("want ErrUnpriceable, got %v", err)
		}
	}
}

func TestProviderLookup(t *testing.T) {
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	p, ok := c.Provider("exa")
	if !ok || p.ID != "exa" || len(p.Tools) == 0 {
		t.Fatal("expected Exa and its tools")
	}
	if _, ok := c.Provider("unknown-provider"); ok {
		t.Fatal("expected unknown provider lookup to fail")
	}

	id := p.Tools[0].ID
	p.Tools[0].ID = "changed"
	again, ok := c.Provider("exa")
	if !ok || again.Tools[0].ID != id {
		t.Fatal("changing the returned provider changed the catalog")
	}
}

// TestExits fails for a tool that takes an address or a message until someone
// decides whether it can carry data out: mark it exit in its YAML, or say here
// why it can't. In an exit tool, each input that holds an address must be marked
// with its kind, or a key that is limited to some sites could send data elsewhere.
func TestExits(t *testing.T) {
	const filter = "only narrows a search, so nobody visits it"
	harmless := map[string]string{
		"keenable/search":   filter,
		"octen/search":      filter,
		"search1api/search": filter,
		"tinyfish/search":   filter,
		"valyu/search":      filter,

		"aiark/export-person id":              "a number of theirs",
		"aiark/mobile-phone name":             "someone's name",
		"hunter/email-finder linkedin_handle": "a name on LinkedIn",
	}
	address := regexp.MustCompile(`(?i)url|link|domain|e-?mail|site|host|web ?page|webhook|callback|recipient|message|^to$`)
	var takesAddress func(p Param) bool
	takesAddress = func(p Param) bool {
		return address.MatchString(p.Name) || address.MatchString(p.Description) ||
			p.Items != nil && takesAddress(*p.Items) || slices.ContainsFunc(p.Properties, takesAddress)
	}
	unused := maps.Clone(harmless)
	for _, match := range embedded(t).Search(Filter{}) {
		name := match.Provider.ID + "/" + match.Tool.ID
		if !match.Tool.Exit {
			if slices.ContainsFunc(match.Tool.Params, takesAddress) && harmless[name] == "" {
				t.Errorf("%s takes an address or a message: can it carry data out?", name)
			}
			delete(unused, name)
			continue
		}
		if !slices.ContainsFunc(match.Tool.Params, namesSite) {
			t.Errorf("%s has no input marked as an address, so a key limited to some sites can never call it", name)
		}
		for _, p := range match.Tool.Params {
			if p.Type == ParamInteger || p.Type == ParamBoolean || p.Enum != nil || namesSite(p) || !takesAddress(p) {
				continue
			}
			input := name + " " + p.Name
			if harmless[input] == "" {
				t.Errorf("%s may hold an address: mark which kind", input)
			}
			delete(unused, input)
		}
	}
	for name := range unused {
		t.Errorf("%s doesn't need a reason anymore", name)
	}
}

// TestCategories keeps the category list honest: every value has a label and
// at least one tool, so the list has no dead entries customers would see empty.
func TestCategories(t *testing.T) {
	used := make(map[Category]bool)
	for _, tool := range embedded(t).Tools() {
		used[tool.Category] = true
	}
	for _, c := range Categories() {
		if c.Label() == "" || !used[c] {
			t.Errorf("category %q: label %q, used %v", c, c.Label(), used[c])
		}
	}
	if Category("data").Label() != "" {
		t.Error("unknown category has a label")
	}
}

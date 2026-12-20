# Catalog backlog

Tools we found but could not add yet, grouped by what the relay or the catalog format must support first.
We will support however a tool works; this file is the list of what that takes. When a capability lands,
add its tools and delete their lines here.

Facts come from each provider's official pages (see `source` in the YAMLs once added). Prices below are
what we read on the date in the heading; check again before adding.

## At a glance

Every provider we looked at and did not add, by reason. Details are in the sections below.

- **Async (submit, then poll):** dropcontact, enrow, most of icypeas, wiza, lusha waterfall, enrichlayer
  work email, bounceban, sumble people, apify actors, dataforseo standard tasks, outscraper by default,
  fullenrich enrich, aiark email finder, ocean.io reveals, sixtyfour people intelligence, fiber AI batch,
  forager bulk.
  These wait for the async runtime.
- **No public or readable price:** apollo, crunchbase, kickbox, neverbounce,
  prospeo, serper, finnhub, moz, pappers, tikhub, serpstat, ahrefs, semrush, data365, kaspr, contactout,
  adyntel, qwant (no public API), opencorporates (from £225 a month for 500 calls), creditsafe,
  companies house (free; Basic auth), crustdata (credits known, USD on request), aviato, fiber AI (credits
  known, USD not found), ocean.io (credits known, pricing page 403), blitzapi (per-record price not shown),
  sixtyfour (credits known, USD not found), fullenrich people lookup (cost not stated), adzuna (no
  published price; commercial use and resale need a licence agreement), verifalia (EU company, Padova;
  pack prices not rendered), clearout (pack prices not shown), debounce (only "from $0.00045 per check"),
  vonage number insight (pricing 403; sunsets 2027-02-04), ipqualityscore (per-lookup price not public),
  here and tomtom geocoding (prices behind contact or detail pages), whoisxml (pricing page rendered empty;
  1 credit per lookup, 5 with fresh data), keepa (token schedule public, money price only in the
  dashboard), barcodelookup ($99 a month for 5,000 calls; no per-call or overage price), tripadvisor
  (legacy Content API deprecated; Terra from $0.009 per entity, endpoint rates not confirmed), wikimedia
  enterprise (bespoke), similarweb (credits, no currency price), domaintools, securitytrails, yelp
  engagement metrics and Yelp AI, captain verify (EU, servers in France; 1 credit per check, pack prices
  not in the page text), quickemailverification ($4 for 500 credits; credits per check not stated),
  emaillistverify ($5 for 1,000 credits; credits per check not stated, API reference empty), radar ("from
  $0.50 per 1,000", quote from sales), openregister (pricing page 403; docs give €0.01 a credit only as
  extra credits on Pro, whose price isn't shown), zenserp (old docs 410, new docs render no endpoints;
  Small $49.99 a month for 25,000 searches), serphouse (docs 404; Basic $29.99 a month), scrapeninja
  (sold through APIRoad; no price readable), topograph (EU, Azure France; per-country check prices only
  after sign-up, e.g. Germany company data €3), kompany (Moody's, Vienna; EUR tier table, but products
  are not mapped to tiers publicly), stadia maps (docs 403; 20 credits per geocode, Starter $20 for
  1,000,000 credits).
- **Flat subscriptions, no per-call price:** tiingo, eodhd, twelvedata, alphavantage, polygon, geoapify,
  opencage, newsapi, gnews, mediastack, ipinfo, ipgeolocation, abstractapi, numverify, ensembledata,
  majestic, locationiq ($45 a month), ip2location ($49 a month for 150,000), newsdata.io ($199.99 a month
  for 20,000 credits), thenewsapi (daily request quotas), ipapi.co ($15 a month for 60,000), ipdata ($50 a
  month billed yearly for 50,000 a day; EU endpoint eu-api.ipdata.co keeps data in Paris, Ireland,
  Frankfurt), fantastic.jobs ($45 a month for 5,000 jobs; 1 credit per job returned).
- **Cost not known before the call:** avesapi (queries with search operators such as `site:` cost 25
  credits instead of 1; Starter $50 for 25,000), urlbox (each 30 s of render time and each 5 MB is another render), spider (bandwidth plus compute), jina (tokens), crawlbase (site
  difficulty), scrapfly (bandwidth), firecrawl scrape (PDF pages), marketstack (per symbol), datagma
  phone search.
- **Format or relay feature missing:** google-places, jina (fixed headers); outscraper (fixed `async=false`);
  forager (account ID in the path); foursquare (fixed `X-Places-Api-Version`);
  tomba, predictleads, se ranking, wikimedia, dataforseo, oxylabs, zyte, twilio lookup, voilanorbert, snov.io (auth shapes); dataforseo, thecompaniesapi (body shapes); openweather,
  exa contents, decodo headless (parameter types); mojeek (GBP); brightdata (per-account zone).
- **Closed to new customers:** google programmable search (JSON API closed; existing users move by 2027-01-01).
- **Licence forbids reselling the API:** builtwith, wappalyzer, google maps platform (see Licensing).
- **Researched by codex, price not confirmed on a second read:** canopy (codex: $0.01 a request after
  100 free a month; reviews also need a customer `AMAZON_COOKIE` header), debounce (codex: $15 for 5,000 credits;
  the pricing slider rendered empty; EU hosting in Germany is confirmed at
  https://debounce.com/data-retention-policy/), kickbox (codex: $5 for 500; kickbox.com refuses our
  fetcher), pappers (codex: €0.02 a credit from the €4,000 pack; per-call credit costs not readable).
- **Not for new customers:** clearout pay-as-you-go ("no longer an available option for new users").
- **Not found:** scrapingfish (DNS fails), mails.so (pricing and docs 404), truemail (redirects to
  getprospect.com), leadsforge, getleads.io, dropleads, leadocean, millionphones, datalegion (no official
  site reached; need URLs), jobspipe (domain parked).
- **Endpoints not read yet:** tinyfish fetch, keenable fetch, mojeek (docs site down), serper
  (pricing read: $50 for 50,000 credits; API docs not linked from serper.dev), scrape.do and scrapingant
  option costs, newsapi.ai (Event Registry, Slovenia; tokens $18 per 1,000 on the 5K plan, article search
  1 token; endpoint table in https://eventregistry.org/static/api.yaml not read).

## Capabilities the relay or format needs (last checked 2026-12-20)

### Async jobs (submit, then poll or webhook)

The relay holds a reservation while a provider works, polls or receives a webhook, then settles.

- **enrow** (EU, AWS Paris): every endpoint. Email finder 1 credit per email found, phone 40 credits,
  verifier 0.25. Pro plan €75 for 10,000 credits.
- **dropcontact** (EU): batch enrich, EUR prices.
- **icypeas**: email search, email verification, domain search.
- **wiza**: individual reveals answer `queued`; email 2 credits, phone 5, profile 1.
- **lusha**: waterfall enrichment can return a job to poll.
- **enrichlayer**: work email lookup (3 credits) answers 202 and calls a `callback_url`.
- **bounceban**: standard verify may answer "verifying".
- **sumble**: people API.
- **apify**: actor runs (`run-sync` waits up to 300 s; the async run is the default). Price is set per actor.
- **dataforseo**: standard (non-live) task mode.
- **lemlist**: enrichment (single and bulk up to 500) submits, then you fetch the result by ID; also Basic
  auth. Email 5 credits, phone 25, LinkedIn 1; pay-as-you-go $0.10 a credit
  (https://help.lemlist.com/en/articles/8944295-credits-how-they-work).
- **serpwow**: batches. Live search is sync but echoes our key in `search_metadata` and pagination links
  (see "Credentials in upstream responses"). 10,000 searches $120 a month, $0.024 overage.
- **coresignal**: bulk job collect by IDs or query creates an export.
- **traject (rainforest, bluecart, backyard, countdown)**: collections and batches.
- **builtwith, wappalyzer**: bulk and recursive lookups return jobs (also blocked by licensing).

### Fixed request headers and parameters set by the catalog

A tool declares headers or parameters the relay always sends (never from the caller).

- **outscraper**: Google Maps search is async by default; `async=false` makes it answer inline. $3 per
  1,000 places after the first 500 free; `limit` up to 500 places per query, results at `data[]`
  (https://docs.outscraper.com/endpoints/google-maps-search/). Header `X-API-KEY`.

- **google-places** (Places API New): `X-Goog-FieldMask` is required and picks the SKU (Pro $32,
  Enterprise $35, Enterprise + Atmosphere $40 per 1,000 Text Search calls). We would fix the mask per tool.
- **jina**: `X-Token-Budget` would cap token billing, making reader and search cappable.
- **foursquare**: Places API needs `X-Places-Api-Version: 2025-06-17` next to bearer auth. Pro $15,
  Premium $18.75 per 1,000 calls on the first paid tier (https://foursquare.com/pricing/).
- **wappalyzer**: a single-site live lookup is sync only with a fixed `recursive: false` (3 credits).
- **scrapeless**: web unlocker body needs a fixed `"actor": "unlocker.webunlocker"` and nested `input.url`;
  $1 per 1,000 successful requests, pay as you go (https://www.scrapeless.com/en/product/web-unlocker).
- **serply**: proxy location and device are request headers (`X-Proxy-Location`, `X-User-Agent`).

### More auth shapes

- **Two headers**: tomba (`X-Tomba-Key` + `X-Tomba-Secret`), predictleads (`X-Api-Key` + `X-Api-Token`;
  $0.04 a credit; enrich 1 credit per page of up to 1,000, discover 1 per match).
- **Authorization with a custom scheme**: se ranking (`Authorization: Token <key>`; $50 for 250,000
  credits, bulk keyword metrics 100 credits per call).
- **API key in the JSON body**: scrapeowl (`api_key` field; $29 a month for 250,000 credits, 1 credit
  without JS, 5 with `render_js`, 10 or 25 with premium proxies).
- **Expiring tokens from a login**: wikimedia enterprise (24-hour bearer from username and password).
- **HTTP Basic** (`user:password` or `key:`): dataforseo, oxylabs, zyte, verifalia, vonage, twilio,
  voilanorbert (any username, token as password; domain search 1 credit per found email, Valet $39 a month
  annual for 1,000 leads).
  Twilio Lookup v2 is a good candidate: line type intelligence $0.008, caller name $0.01, identity match
  $0.10 per request, chosen by the `Fields` parameter; an Ireland (IE1) endpoint exists,
  https://lookups.dublin.ie1.twilio.com, though Twilio "does not guarantee that all data will remain
  within your selected Region".

### OAuth client credentials

- **snov.io**: exchange client ID and secret at `POST https://api.snov.io/v1/oauth/access_token`, then
  Bearer. Profile by email 1 credit (free when nothing found); Starter $36.75 a month (annual) for 1,500
  credits. Email finder and verifier are async (start, then poll).
- **amadeus** and similar travel APIs (not researched yet).

### Request body shapes

- **Top-level JSON array**: dataforseo (`[{task}]`). Prices are known: Google organic live $0.002 per 10
  results (by `depth`), backlinks summary $0.024036, Google Ads search volume $0.09 per task, on-page
  instant pages $0.00015 per page.
- **JSON string holding an array**: thecompaniesapi search (`query` is a JSON-array string).

### Parameter and pricing features

- **Decimal numbers**: openweather (`lat`, `lon`), valyu (`relevance_threshold`, `max_price`),
  searchapi (`latitude`, `longitude`).
- **`when` on a boolean**: exa contents (each of `text`, `highlights`, `summary` adds $0.001 per page).
- **`when` on an absent parameter**: decodo `headless` (setting it at all turns on JS rendering:
  $0.75 instead of $0.50 per 1,000 standard).
- **Price per item in a comma-separated string**: marketstack (per symbol), builtwith (per domain).
- **Counting a root JSON array or nested arrays**: captaindata people and company search (1 credit per
  request plus 1 per result, root array), outscraper (places grouped per query inside `data`).
- **Settling per page fetched**: traject `max_page`; rainforest search + product adds a credit per product.
- **`when` on a string being present**: tavily map with `instructions` costs 2 credits per 10 URLs, not 1.
- **Unstructured query bodies**: coresignal jobs search (Elasticsearch DSL; preview 20 credits).
- **Per-result row pricing**: spyfu ($0.20 per 1,000 rows for keyword info, $2.50 for related keywords).

### Credentials in upstream responses

- **serpwow**: live search returns our key in `search_metadata` and pagination links. The relay would have
  to strip it before the guard and the caller see the result.

### Charges known only from the response

- **crawlbase**: site difficulty multiplier (x1.5 up to x20) is in the `X-Domain-Complexity` header.
  Would need: reserve the maximum, settle from a response header.
- **scrapfly**: response bandwidth above 1 MB is billed. Scrapfly offers `cost_budget` and a
  `?cost=true` estimate, which may make it cappable.
- **spider**: billed by bandwidth and compute time.
- **firecrawl scrape**: `parsers` default to `pdf`, which may bill per page; JSON format adds 4 credits.
- **datagma** phone search: 30 credits per phone returned, count not capped.

### More currencies

- **GBP**: mojeek (EU: "infrastructure is owned and operated in Europe with no sub-processors",
  https://www.mojeek.com/services/search/web-search-api/). £2 per 1,000 queries on Startup.

### Per-customer provider setup

- **forager**: the path holds the account ID (`/api/{account_id}/...`), and the phone lookup answers a
  top-level JSON array. Starter $50 a month for 3,750 credits; mobile lookup 15 credits, emails 5, both
  charged only when found (https://www.forager.ai/pricing).

- **brightdata**: Web Unlocker ($1.5 per 1,000) needs a `zone` the account owner creates. Works with
  the customer's own key; on ours we would fix our zone in the catalog.

## Pricing decisions needed

### Flat subscriptions (no per-call price)

Decide whether we set our own per-call price against a flat monthly cost.

- Finance: tiingo, eodhd (EUR), twelvedata, alphavantage, polygon/massive (has an x402 pay-per-call page,
  not read yet).
- Geo: geoapify (EU, Hetzner: https://www.geoapify.com/privacy-policy/), opencage (EU, Germany and
  Finland: https://opencagedata.com/gdpr). Both are strong EU candidates.
- News: newsapi, gnews (EUR), mediastack.
- IP and phone: ipinfo, ipgeolocation, abstractapi, numverify.
- Social: ensembledata ($100 a month for 1,500 units a day).
- SEO: majestic (€379.99 a month with unit quotas).

### Licensing

Market data plans often forbid redistribution (Financial Datasets Personal, Tiingo Power). Serving them on
our key needs commercial or redistribution plans; a customer's own key avoids it.

- **builtwith**: the standard data licence prohibits pass-through API access; needs separate permission
  (https://builtwith.com/data-licensing). Starter $149 for 10,000 credits.
- **wappalyzer**: embedding data in a customer-facing product needs written permission
  (https://www.wappalyzer.com/terms). Live lookups 3 or 5 credits.
- **google maps platform** (geocoding $5 per 1,000 after 10,000 free): the terms say the customer will not
  "sell, resell, sublicense, transfer, or distribute the Services" (§3.2.1(b)) or "re-distribute the
  Google Maps Core Services" (§3.2.3(d)(i)), https://cloud.google.com/maps-platform/terms. Customer's own
  key only, if at all; ask Google first.

## Not readable or not public

- No public API price: apollo, crunchbase, ahrefs (Enterprise), semrush (unit price unpublished, CSV),
  data365 (sales-gated), kaspr (API on request), contactout (API pages 404), adyntel (pricing 404),
  qwant (no public API).
- Pages the fetcher could not read: prospeo pricing (credits known: 1 per email found, 10 per mobile,
  none on no match; credit price unknown), mojeek docs (HTTP 500), serper, finnhub, moz, pappers, kickbox, neverbounce,
  tikhub (prices only in the logged-in marketplace), serpstat (pricing 404).
- Prices read, endpoints not read yet: tinyfish fetch, keenable fetch.

## Left out of providers we already have

Each YAML's comment says what it leaves out and why. The larger gaps:

- serpapi: engines other than Google.
- brave: local POIs.
- pdl: IP and job title enrichment.
- hunter: enrichment endpoints.
- linkup: structured output (JSON schema object).
- valyu: proprietary datasets (SEC filings, patents; up to 4.8 credits per result).
- x: expansions and field selectors (expansions return extra users, each charged).
- hasdata: Web Scraping API (1, 5, 10 or 15 credits by JS rendering and proxy; docs don't map
  `proxyType` values to prices), Google Maps.
- handelsregister: features, AI mode (+20), realtime (+10), search filters, persons, documents, signals.
- ipregistry: hostname lookup (cost not stated), batch (n + 1 credits).
- captaindata: people and company search, company employees (root arrays), `full_enrich`.
- openweather: One Call 4.0 timelines (decimal `lat`/`lon`).
- coresignal: jobs search (Elasticsearch DSL) and bulk collect (async).
- traject (rainforest, bluecart, backyard, countdown): `max_page`, collections, paid enrichments,
  account utilities. Backyard covers Home Depot only; Lowe's is not confirmed.
- yelp: engagement metrics (partner access), Yelp AI (preview).

## Reselling terms audit (2026-12-20)

Question asked of each provider's published terms: may we run a pay-per-call relay that forwards customers'
requests through our own key and returns the provider's data? Quotes come from fetched pages, read by
research agents and not re-checked by hand. This is a reading of the terms, not legal advice. Several
terms were read only in part (telnyx, leadmagic, datagma, trestle).

- **Forbidden by default, needs a written agreement:** coingecko (§4.1.6), firecrawl (§3, §5.d), zenrows
  (resale needs a separate agreement), ipregistry (redistribution needs an Enterprise licence), apiflash
  (§3.5(xi)), kagi ("proxy" and "resell" barred unless agreed in writing), datagma (§6, §8), airscale
  (§1.2), aiark (§4.2, §6.1), trestle (§3.3.1; resale only with permission, §3.3.3), emailable,
  mailboxvalidator, olostep, keenable, diffbot, thecompaniesapi, captaindata (ToS; API terms not read),
  bouncer (2018 terms, weak wording).
- **Restricted, needs approval or a plan upgrade:** financialdatasets (redistribution only on Professional
  with attribution; raw pass-through through APIs barred, §4(d)), serpapi (§2, "resell ... without express
  written permission"), tavily (§2, API "may not be made available to any third party"), mapbox
  (non-sublicensable), telnyx (relaying voice traffic barred, §11.19; SMS not verified), findymail (an API
  offered to third parties needs prior approval), leadmagic (key sharing barred; "resale of raw search
  access"), companyenrich (needs a Partner/OEM agreement), northdata (prior written consent), societeinfo
  (needs a redistribution partnership), icypeas (resale allowed under §7 with the §8 conditions),
  millionverifier, you.com, parallel, sociavault ("without proper rights", undefined).
- **Allowed, with conditions:** theirstack (§4.12 allows an API proxy; no caching across customers, tell
  customers the source, flow its limits down in customer terms), anymailfinder (only as part of our own
  product, never name it as the source, no key sharing), scrapecreators (§06 allows resale outright),
  scrapingdog (redistribution of returned data allowed; key forwarding not mentioned).
- **Terms could not be read:** x, yelp, openweather, pdl, hunter, zerobounce, brave (storage needs a custom
  plan), perplexity, exa (terms are an unreadable PDF), scrapingbee, scraperapi, decodo, hlrlookup,
  numlookupapi, screenshotone, enrichlayer, skrapp, coresignal, kvk, reoon, linkup, valyu, tinyfish, octen.
- **Not checked yet:** contextdev, search1api, searchapi, valueserp, scaleserp, scrapedo, scrapingant,
  hirebase, hasdata, serply, webscrapingapi, mailercheck, implisense, handelsregister, rainforest, bluecart,
  backyard, countdown, parallel-eu, zerobounce-eu.

Decision needed: for each forbidden or restricted provider, either ask for a written reseller agreement,
serve it only on the customer's own key (needs a catalog flag), or drop it.

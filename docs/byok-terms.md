# BYOK terms review (2026-12-20)

Question: may a customer give their API key to a third-party service that calls the API on their behalf?
Verdicts and quotes from each provider's own documents, gathered by research agents. Spot-checked verbatim: hunter, trestle, scrapingant, keenable. This is a reading of the terms, not legal advice; a human approves each provider in its YAML `approval` block.

"allowed" mostly means the provider documents putting its key into another product (Zapier, Clay, n8n, MCP clients). Hosted tools that store the key (Zapier, Clay, n8n cloud, Databar, Tavus) are closer to us than local MCP clients, where the key stays on the customer's machine.

### aiark — allowed
- Quote: "Configure your AI development tools to connect to this server. Replace `{YOUR-API-KEY}` with your API key from the AI Ark dashboard." (AI Ark MCP Server Setup)
- Source: https://docs.ai-ark.com/page/mcp
- Note: AI Ark shows customers putting their API key in Cursor, Windsurf, and Claude Desktop configurations. Sections 1.2–1.3 of its [Terms and Conditions](https://ai-ark.com/terms) separately govern authorized human users, named seats, and login sharing.

### airscale — allowed
- Quote: "You can generate an API key and connect Airscale to tools like Clay." (API & automation)
- Source: https://docs.airscale.io/usecases/quick-beginner-guide
- Also: "Sharing your Account or password with others is prohibited" (§2) — https://airscale.io/terms-of-service
- Note: The official guide documents using an Airscale API key in an external tool. The terms address sharing the account or password, and Airscale’s [API overview](https://docs.airscale.io/api-reference/api-overview) requires a paid plan.

### anymailfinder — restricted
- Quote: "The Customer shall not share, sell or sub-license its account, credentials or API keys to any other business." (§6.2, Permitted integrations and use of Data)
- Source: https://anymailfinder.com/legal/terms-of-service
- Also: "Paste your API key (available on the Anymail Finder API settings page)" (§2, Connect your Anymail Finder account) — https://help.anymailfinder.com/en/article/how-to-integrate-anymail-finder-with-zapier-1m6cavb/
- Note: §6.2 allows authorized software to act on the customer’s own account, and the [Acceptable Use Policy](https://anymailfinder.com/legal/acceptable-use-policy) describes connections by API key or OAuth. The same provisions bar giving credentials to another business, so confirm whether agentsrouter’s encrypted server-side custody qualifies as an authorized integration.

### apiflash — restricted
- Quote: "permit any third party to use the Services on your behalf, you shall be solely responsible for ensuring such third party's compliance with these Terms." (§2.1)
- Source: https://apiflash.com/terms_of_service
- Also: "Its HTTPS endpoint authenticates them with the same access keys as the API." (MCP server) — https://apiflash.com/documentation
- Note: The terms contemplate delegated use and make the customer responsible for the delegate’s compliance. §9.4 also requires key confidentiality and the account holder’s express permission for use of their key.

### backyard — forbidden
- Quote: "You may not share your account" (§4.3, Account Sharing or Transfers)
- Source: https://trajectdata.com/traject-data-terms-of-service/
- Note: The [Backyard product page](https://trajectdata.com/ecommerce/backyard-api/) links to these common ScraperAPI terms, which bar sharing account access. The clause addresses accounts and passwords and leaves API keys unnamed, so confirm whether separate Backyard API terms provide a delegation exception.

### bluecart — forbidden
- Quote: "You may not share your account" (§4.3, Account Sharing or Transfers)
- Source: https://trajectdata.com/traject-data-terms-of-service/
- Note: The [BlueCart product page](https://trajectdata.com/ecommerce/blue-cart-api/) links to these common ScraperAPI terms, which bar sharing account access. The clause leaves API keys unnamed, and the [BlueCart API docs](https://docs.trajectdata.com/bluecartapi) describe authentication without granting delegated access.

### bouncer — restricted
- Quote: "Copy your key, and paste it in the ‘Connection’ field, when creating the scenario." (API Key is the key!)
- Source: https://www.usebouncer.com/integrations/make/
- Also: "use the Site and/or the Content for any revenue-generating endeavor or commercial enterprise." (Prohibited activities) — https://www.usebouncer.com/terms-and-conditions/
- Note: Bouncer documents handing an API key to Make. The terms define the API as part of the Site and contain broad commercial-use language, so confirm how that clause applies to a commercial relay.

### brave — restricted
- Quote: "may not share the API Key with any third party other than its affiliates, contractors and agents that need to know the API." (Customer Responsibilities, API Keys)
- Source: https://api-dashboard.search.brave.com/documentation/resources/terms-of-service
- Note: The relay must qualify as the customer’s need-to-know contractor or agent. The license and use restrictions separately limit access to Customer Applications and restrict integrations with unauthorized services.

### captaindata — allowed
- Quote: "We host everything. Just copy the config for your AI tool and add your API key." (Setup in 2 Minutes)
- Source: https://www.captaindata.com/mcp
- Note: Captain Data documents using its key in third-party MCP clients such as Claude Desktop and Cursor, with the key kept local in that setup. The [Terms of Service](https://www.captaindata.com/terms) limit making the service available to third parties, so hosted key custody for a relay deserves a separate check.

### coingecko — restricted
- Quote: "Users may enter their own Demo or paid API keys, with requests made using those keys subject to their respective plans and usage limits." (§8, Does bring-your-own-key (BYOK) change the licensing requirements?)
- Source: https://support.coingecko.com/articles/1043089972-what-are-the-differences-between-commercial-and-custom-licenses
- Also: "you need a paid API plan (Basic, Analyst, Lite, Pro, Pro+ or Enterprise) for commercial rights, even when users bring their own API keys." (Does bring-your-own-key (BYOK) change the licensing requirements?) — https://www.coingecko.com/en/api/enterprise/data-license
- Note: CoinGecko expressly permits customer keys and requires a separate paid commercial plan for the operator of a sold product. Its licensing page asks operators to describe relay and caching behavior so CoinGecko can confirm the right setup.

### companyenrich — restricted
- Quote: "share your account credentials or API keys with anyone other than your employees, contractors, and service providers acting on your behalf;" (§2, Restrictions and Use of Materials and Content, item 2)
- Source: https://companyenrich.com/terms-and-conditions
- Note: Section 2 expressly permits key sharing with service providers acting for the customer, and §5.1 requires secure access. Confirm whether the relay falls under §5.4, which requires a Partner Agreement for standalone pass-through access to the service or data.

### contextdev — forbidden
- Quote: "share, sell, or publish your API keys, or use another customer’s API keys;" (§6.3, Protecting the Services)
- Source: https://www.context.dev/term
- Also: "Paste your Context.dev API key into the API Key field" (Connect Poke) — https://www.context.dev/integrations/poke
- Note: Section 6.3 bars key sharing and separately requires a written agreement for standalone pass-through access. Context.dev documents key entry for its Poke integration, but the terms contain no general exception for a relay.

### coresignal — allowed
- Quote: "However, if you want to use other platforms to send your requests, you can get your API key here for authentication elsewhere." (Use your API key)
- Source: https://docs.coresignal.com/self-service/account-management/authentication-and-api-keys
- Also: "In n8n, go to Credentials > Add Credential > Coresignal API" (Authorization, Add Credential) — https://docs.coresignal.com/integrations/n8n
- Note: The docs explicitly support sending requests through other platforms and list both cloud and self-hosted n8n.

### countdown — forbidden
- Quote: "You may not share your account" (§4.3, Account Sharing or Transfers)
- Source: https://trajectdata.com/traject-data-terms-of-service/
- Note: The [Countdown product page](https://trajectdata.com/ecommerce/countdown-api/) links to these common ScraperAPI terms, which bar sharing account access. The clause leaves API keys unnamed, and the [Countdown account API docs](https://docs.trajectdata.com/countdownapi/account-api) describe account-key authentication without granting delegated access.

### datagma — restricted
- Quote: "You may not share your API key with any third party without our prior written consent." (§8, APIs)
- Source: https://datagma.com/en/terms
- Also: "Datagma supports BYOK (Bring Your Own Key) on Fullenrich, BetterContact, and GetCargo." (Frequently asked questions) — https://datagma.com/en
- Note: The named integrations establish a BYOK precedent. Section 8 limits API use to internal business needs and requires Datagma’s prior written consent for agentsrouter to receive keys.

### decodo — restricted
- Quote: "You’ll need an API key to authenticate your requests." (Do I need a Decodo account to use the node in n8n?)
- Source: https://decodo.com/integrations/n8n
- Also: "for time sharing, hosting, service provider or like purposes" (Intellectual property) — https://decodo.com/legal/license-agreement
- Note: Decodo supports n8n using a customer’s Web Data API key. Its license separately restricts service-provider and hosting uses, so confirm coverage for a general relay and which Decodo products it may call.

### diffbot — restricted
- Quote: "Enter your API token and provide a connection name (optional)." (Connect Diffbot to Make)
- Source: https://www.diffbot.com/products/knowledge-graph/make
- Also: "sublicense, resell, rent, lease, transfer, assign, time share, or otherwise commercially exploit or make the Service available to any third party" (Use Restrictions) — https://www.diffbot.com/company/terms
- Note: Diffbot documents customer-token entry in Make, while its terms broadly restrict making the service available to third parties. Confirm that the proposed relay qualifies as a customer integration under those terms.

### emailable — allowed
- Quote: "the integration can be removed in the Databar dashboard or by deleting the API key in the Emailable dashboard." (How do I remove the Databar integration?)
- Source: https://emailable.com/integrations/databar/
- Also: "It is up to you as the account owner to keep your password and API key confidential." (Security, Accounts, and Passwords) — https://emailable.com/terms-of-service/
- Note: The Databar FAQ documents an external service calling the API under the customer’s account and consuming the customer’s Emailable credits.

### enrichlayer — allowed
- Quote: "After Sculptor configures the action, replace `{{api_key}}` in the Authorization header with your actual Enrich Layer API key." (Add your API key)
- Source: https://enrichlayer.com/integrations/clay-setup
- Also: "You are solely responsible for maintaining the confidentiality of your account credentials, including your username, password, and any API keys provided to you." (§3.2, Account Security) — https://enrichlayer.com/terms-of-use
- Note: Enrich Layer explicitly documents entering the customer key into Clay’s HTTP API configuration. The public terms page refers readers to a fuller terms document without linking it, so any applicable customer agreement still warrants review.

### exa — allowed
- Quote: "Add the `x-api-key` header to the MCP server configuration:" (Use an API key)
- Source: https://exa.ai/docs/get-started/exa-mcp
- Also: "resell, lease or sublicense the Services to any third party without our prior consent;" (§4.2(e)) — https://exa.ai/assets/Exa_Labs_Terms_of_Service.pdf/#page=3
- Note: Exa documents configuring third-party MCP clients with the customer’s key, including n8n Header Auth on its [MCP setup page](https://exa.ai/mcp). The terms separately restrict resale, leasing, and sublicensing.

### financialdatasets — restricted
- Quote: "For production agents built on Anthropic’s hosted Managed Agents platform, authenticate with your API key using a `static_bearer` vault credential." (Claude Managed Agents)
- Source: https://docs.financialdatasets.ai/mcp-server
- Also: "A Personal license does not permit use by or on behalf of any business or organization, and it does not permit Redistribution." (§4, How You May Use the Data) — https://www.financialdatasets.ai/terms-of-use
- Note: Financial Datasets documents third-party hosted custody for production agents. Confirm the plan required for the proposed relay, since business use requires Professional licensing and output redistribution has separate plan and attribution requirements.

### findymail — forbidden
- Quote: "You may not share your account credentials or API keys with third parties" (Acceptable Use Policy, Using Findymail data in your own product)
- Source: https://www.findymail.com/acceptable-use-policy/
- Also: "Grab your API key and enter it in the extension's settings." (How it works) — https://www.findymail.com/integrations/zoho-crm/extension/
- Note: The AUP allows agents and service providers to act on a customer's behalf but expressly bars handing them the customer's key. The Zoho instructions cover the Findymail extension specifically.

### firecrawl — restricted
- Quote: "You agree not to provide any other person with access to this Service or portions of it using your username, password, or other security information." (§3, Log-in Information)
- Source: https://www.firecrawl.dev/terms-of-service
- Also: "Click on the Firecrawl node, select 'Create New Credential', paste your API key, and save." (Connect Your API Key) — https://www.firecrawl.dev/integrations/n8n
- Note: Firecrawl expressly documents key entry into n8n. The terms use broader security-information language, so the n8n instructions are insufficient to establish permission for a separate hosted relay.

### handelsregister — restricted
- Quote: "Der Kunde ist verpflichtet, die Zugangsdaten, die er mit Registrierung erhält, so zu verwahren, dass diese Dritten nicht zugänglich sind." (AGB §4.5)
- Source: https://handelsregister.ai/en/terms
- Also: "Installiere den Node mit dem Verifiziert-Abzeichen und hinterlege deinen API-Schlüssel." (n8n) — https://handelsregister.ai/de/mcp
- Note: The terms require credentials received at registration to be kept inaccessible to third parties and §6.4 limits handing the platform to others. The verified n8n integration expressly takes an API key, so confirm whether that treatment extends to an independent hosted relay.

### hasdata — restricted
- Quote: "Enterprise account usage is strictly limited to employees of the organization that has signed up for the enterprise account." (§2, Account Terms)
- Source: https://hasdata.com/terms-of-use
- Also: "Copy your API key from the HasData dashboard and use it to create a connection." (Connect your account) — https://hasdata.com/integrations/make
- Note: HasData documents key-based access in Make and imposes general credential confidentiality. The employee-only enterprise clause limits reliance on that integration evidence across plans.

### hirebase — restricted
- Quote: "Keep your credentials and keys confidential. They may be used only by you and by your employees and contractors acting on your behalf." (§3, Accounts and API keys)
- Source: https://www.hirebase.org/terms
- Also: "or put their API key in your secret store for you." (Which path is yours?) — https://www.hirebase.org/agents
- Note: §4 expressly allows connected apps to act on the customer's plan, subject to data-use limits, while §6 broadly limits sharing keys and outside account use. The agent guide supports a customer-authorized secret-store flow, and the proposed relay should qualify as a connected app or contractor acting for the customer.

### github — allowed
- Quote: "through a third party product that accesses GitHub" (§H, API Terms)
- Source: https://docs.github.com/en/site-policy/github-terms/github-terms-of-service#h-api-terms
- Note: People sign in through our GitHub App with their own account. Reviewed 2026-12-23.

### hlrlookup — forbidden
- Quote: "You may not allow any third party, related or unrelated, to use your account." (§1, What we expect from you)
- Source: https://www.hlr-lookups.com/en/terms-of-service
- Note: The terms permit reselling lookup services and results obtained through one's own account. The separate account-use clause bars a third-party relay using the customer's account.

### hunter — allowed
- Quote: "including use of the API through a third-party product that accesses the Services" (§4, Hunter API)
- Source: https://hunter.io/terms-of-service/
- Also: "Used by Cursor, Gemini CLI, the OpenAI Responses API, and clients that use mcp-remote." (MCP Authentication, API key) — https://hunter.io/api-documentation/v2/
- Note: The API terms expressly contemplate third-party products under the same agreement, and the developer docs identify external clients that authenticate using the customer's API key.

### icypeas — allowed
- Quote: "This is the method to use with no-code tools (Make, Zapier, n8n, Google Sheets)." (Authentication, Option 1: API key only)
- Source: https://api-doc.icypeas.com/authentication
- Also: "You agree not to disclose Your password to any third party." (§3, User Accounts) — https://www.icypeas.com/legal/terms-of-service
- Note: Icypeas specifically recommends API-key-only authentication in these external tools, and its Zapier guide uses the customer's key in the Authorization header. The terms separately restrict disclosure of the account password.

### implisense — forbidden
- Quote: "die Weitergabe von Zugangsdaten oder API-Schlüsseln an Dritte sowie die Nutzung durch mehrere Personen unter einem Konto;" (Platform AGB §6, Nutzungsrechte und zulässige Nutzung)
- Source: https://app.implisense.com/de/agb
- Also: "Then sign in via /mcp and paste your API key." (MCP setup, Claude Code) — https://implisense.com/en/products/api
- Note: The platform terms expressly prohibit giving API keys to third parties. The Claude Code instructions show a client authenticating to Implisense's MCP server and do not establish permission for hosted custody by a separate relay.

### ipregistry — forbidden
- Quote: "You may not disclose your credentials to any other party." (§4, API usage)
- Source: https://ipregistry.co/terms
- Also: "Add to ~/.cursor/mcp.json, with one of your API keys:" (Connect in your client, Cursor) — https://ipregistry.co/docs/mcp
- Note: The disclosure ban expressly follows the production API credential requirement. The MCP docs show an API key in a local client configuration and do not establish permission for a hosted relay to hold it.

### kagi — restricted
- Quote: "as a standalone product, bulk feed, dataset, or substitute for direct Kagi API access, unless we agree in writing." (What you may not do, API proxying clause)
- Source: https://kagi.com/privacy/api
- Also: "It supports OAuth login with your Kagi account, or you can also use the API key generated above if you wish." (Quick Start, Step 2.3) — https://help.kagi.com/kagi/api/quick-start.html
- Note: Kagi documents API-key access through its own MCP server and requires customers to keep keys secret. Written agreement is required if the relay is a standalone API proxy or a substitute for direct access, a classification to confirm with Kagi.

### keenable — allowed
- Quote: "Tavus stores the key with the tool and shows it masked afterwards." (Use an API key)
- Source: https://docs.keenable.ai/integrations/tavus
- Also: "solely for your internal business purposes" (Terms of Service, API license) — https://keenable.ai/terms
- Note: Keenable explicitly documents a hosted third party storing the customer's key, making API calls from its servers, and charging usage to the customer's organization. The license limits use of API output and the terms also restrict competing services.

### kvk — restricted
- Quote: "Deze identificatiemiddelen zijn strikt persoonlijk en mogen niet worden gedeeld met derden, tenzij KVK hiervoor toestemming heeft gegeven." (Gebruiksvoorwaarden Verstrekking en gebruik Handelsregistergegevens §6.1)
- Source: https://developers.kvk.nl/cms/api/uploads/Gebruiksvoorwaarden_Verstrekking_en_Gebruik_Handelsregistergegevens.pdf#page=3
- Also: "Het is niet toegestaan om API Keys in te voeren en/of te gebruiken op andere websites." (Gebruiksvoorwaarden KVK API, art. 3.2) — https://production-site-nl.kvk.bloomreach.cloud/binaries/content/assets/kvkwebsite-nl/categorie/handelsregister/kvk_api_gebruiksvoorwaarden_nl.pdf#page=2
- Note: The register-data terms identify API codes and require KVK consent to share them. The API-specific terms also bar third-party availability and entry on another website, so obtain express confirmation that any KVK approval covers the proposed dashboard and the customer's agreement.

### leadmagic — restricted
- Quote: "may not be shared with, sold to, or transferred to any third party or used outside that organization." (§11.2, API Keys)
- Source: https://leadmagic.io/legal/terms
- Also: "Paste the same API key into the integration UI; there is no separate Clay key." (Wire into Clay or Zapier) — https://leadmagic.io/help/api-usage/api-overview
- Note: §11 expressly bars third-party key sharing, while the help center directs customers to enter the key into a named integration and §4 recognizes connected service providers. The documented integration does not resolve whether agentsrouter.io can store or use the customer's key.

### linkup — restricted
- Quote: "means Client’s employees, AI agents and services providers authorized by an Administrator to access and use Linkup Platform." (Article 1, Authorized Users)
- Source: https://www.linkup.so/terms-of-use
- Also: "Paste your Linkup API key and save the credential." (n8n, Configuration steps) — https://docs.linkup.so/pages/integrations/n8n/n8n
- Note: Linkup expressly documents hosted key entry and lets an administrator authorize agents and service providers. The terms prohibit making Answers available as a substantially similar or competing service, expressly citing API wrappers, so confirm how that clause applies to the relay.

### mailboxvalidator — allowed
- Quote: "The app requires the MailboxValidator API key so you will need to sign up for a free or paid API plan." (What is the MailboxValidator Zapier?)
- Source: https://www.mailboxvalidator.com/resources/articles/automate-mailing-list-cleaning-with-mailboxvalidator-zapier/
- Also: "MailboxValidator grants a non-sublicensable, non-exclusive, non-transferable right to access and use the Services for internal business purposes." (Grant of Rights) — https://www.mailboxvalidator.com/terms-of-service
- Note: MailboxValidator documents use of the customer's API key in its Zapier app. The terms retain an internal-business purpose limit and require written consent to transfer or sublicense the underlying rights.

### mailercheck — allowed
- Quote: "Copy the token and return to Zapier, paste the token and click on Yes, Continue." (Setting up the Zapier integration)
- Source: https://www.mailercheck.com/help/integrations/zapier
- Also: "You are responsible for keeping your password secure." (§4.2, Accounts, passwords and security) — https://www.mailercheck.com/legal/terms-of-use
- Note: MailerCheck expressly instructs customers to create an API token in MailerCheck and paste it into Zapier.

### mapbox — restricted
- Quote: "Customer may access or use Service Offerings only in its websites/applications that meet the requirements specified in the definition of Licensed Application." (Product Terms §1.2)
- Source: https://cdn.prod.website-files.com/609ed46055e27a02ffc0749b/6ad79764a359d21b46049ea4_Mapbox%20Product%20Terms%20(October%2020%2C%202026).pdf
- Also: "The API access token, Username, and Style ID fields will automatically populate." (Change your background map to a custom Mapbox map) — https://docs.mapbox.com/help/dive-deeper/use-custom-mapbox-styles-in-tableau/
- Note: Mapbox documents token use in Tableau, while its Product Terms require a qualifying Licensed Application with substantial independent functionality and bar distribution of Licensed Map Content by proxy under §2.8.1. Check the planned endpoints and whether the customer-controlled application or its order covers the relay.

### millionverifier — allowed
- Quote: "The next step is to scroll down the settings panel and enter your API key into the api field." (How to Verify Emails with MillionVerifier in Clay)
- Source: https://help.millionverifier.com/integrations/how-to-verify-emails-with-millionverifier-in-clay
- Also: "The Customer may upload files, use the API or MCP, connect its own website or application, or enable a supported third-party integration." (§3, The Services) — https://www.millionverifier.com/policies/terms-of-service/
- Note: The terms allow supported integrations for business customers, and the help center specifically documents entering a customer key in Clay. This establishes acceptance for supported integrations.

### northdata — restricted
- Quote: "only permitted within the scope of the agreed range of services or with North Data’s prior written consent." (General Terms and Conditions, Subject Matter, licence transfer)
- Source: https://www.northdata.com/_agb
- Note: The terms cover the Data API and restrict disclosure of login credentials, but discuss provision of the Data API key separately from registration and login. Confirm that use of the Data API key by a hosted relay is within the agreed service scope or obtain written consent.

### numlookupapi — allowed
- Quote: "Or add the server to any MCP-capable client (Claude Desktop, Cursor, VS Code, ...):" (MCP Server, Connect)
- Source: https://numlookupapi.com/docs/mcp/
- Also: "Users are fully responsible for maintaining the confidentiality of their login details." (Creating an Account) — https://numlookupapi.com/terms-of-service/
- Note: The official MCP setup shows external clients configured to send the customer's API key in the authentication header. The terms address login confidentiality and unauthorized resale.

### octen — allowed
- Quote: "Then select x-api-key under Request headers and enter your key." (Claude, As a Custom Connector)
- Source: https://docs.octen.ai/integrations/claude
- Note: Octen documents entering a raw key into a hosted Claude connector. The public Terms of Service page showed a heading and update date with an empty terms body, so this verdict rests on the documented integration.

### olostep — forbidden
- Quote: "you must treat such information as confidential, and you must not disclose it to any other person or entity." (§5, Log-in Information)
- Source: https://www.olostep.com/terms
- Also: "Click Sign in to Olostep and paste your API key." (Olostep × Zapier, Getting Started) — https://www.olostep.com/integrations/zapier
- Note: Section 5 expressly includes API keys. The Zapier instructions conflict with the general nondisclosure language, and the published terms give no exception for an independent relay.

### openweather — silent
- Quote: "keeping your password and any other account details confidential." (Website terms and conditions of use, §B.11(ii))
- Source: https://openweather.co.uk/api/files/file/Openweather_website_terms_and_conditions_of_use.pdf
- Also: "using an OpenWeather API key inside third-party applications, such as Google Calendar, Garmin apps, watch faces, Home Assistant integrations, or similar external platforms." (How to start to work with OpenWeather API, Support for third-party applications) — https://openweathermap.org/appid#3party
- Note: OpenWeather acknowledges key use in named third-party apps in a support disclaimer. The sale and use terms provide no specific API key-sharing rule, and the support page gives no setup instructions or permission for a relay.

### parallel-eu — restricted
- Quote: "and for whom access to the Services has been purchased hereunder." (§1(a), Definitions)
- Source: https://parallel.ai/customer-terms
- Also: "EU data residency is available to all customers with their existing API key. No enterprise agreement is required." (EU Data Residency) — https://docs.parallel.ai/resources/eu-data-residency
- Note: The EU endpoint accepts the same keys, so the Authorized User conditions apply, including purchased access and binding users to the customer terms. The relay’s role also needs review under the §2(c) service-bureau restriction.

### parallel — restricted
- Quote: "Customer shall bind all Authorized Users to this Agreement’s provisions" (§5(a), Customer Responsibilities)
- Source: https://parallel.ai/customer-terms
- Also: "Create a Parallel API credential in n8n and enter your Parallel API key." (n8n, Installation) — https://docs.parallel.ai/integrations/n8n
- Note: The terms allow authorized contractors and agents with purchased access, and Parallel documents key entry into n8n. Confirm that the relay qualifies under those Authorized User conditions and the §2(c) service-bureau restriction.

### pdl — forbidden
- Quote: "Customer is not permitted to share account login or API key with any other individuals or companies" (§2.3.3, Customer Misuse Of Account)
- Source: https://privacy.peopledatalabs.com/policies?name=services-subscription-agreement
- Also: "Connect the PDL Enrichment APIs with the tools you use every day." (Learn More About Our Zapier Integration, About Zapier) — https://www.peopledatalabs.com/data-lab/integration/zapier
- Note: The Services Subscription Agreement explicitly bars giving the API key to another company. The advertised Zapier integration leaves that prohibition unresolved for a separate relay.

### perplexity — forbidden
- Quote: "For avoidance of doubt, each API Key is Perplexity’s Confidential Information." (§1.2, Definitions)
- Source: https://www.perplexity.ai/en-GB/hub/legal/perplexity-api-terms-of-service
- Also: "not disclose to any third party" (§5.1, Confidential Information) — https://www.perplexity.ai/en-GB/hub/legal/perplexity-api-terms-of-service
- Note: Section 5.2 allows disclosure to qualifying employees of the receiving party and reserves the subcontractor and service-provider exception for Perplexity itself. A customer’s independent relay falls outside those exceptions.

### rainforest — forbidden
- Quote: "You may not share your account with, or disclose your password to, anyone else." (User Accounts and Security, Account Sharing or Transfers)
- Source: https://trajectdata.com/traject-data-terms-of-service/
- Also: "The Account API takes a single parameter, the api_key to retrieve account information from." (Account API, Parameters) — https://docs.trajectdata.com/rainforestapi/account-api
- Note: Rainforest’s product page and docs link to these Traject terms under the ScraperAPI name. Because the key also grants access to account information, the account-sharing ban supports the cautious verdict even though the clause does not name API keys.

### reoon — restricted
- Quote: "Reselling access to the Email Verifier itself, or sharing accounts or keys outside your own team, needs our written permission." (Part B, §4, Using the API and plugin, including in your own products)
- Source: https://www.reoon.com/terms-and-conditions/
- Note: The customer needs Reoon’s written permission to give an outside relay a key, even when the customer pays Reoon directly.

### scaleserp — forbidden
- Quote: "on a Device that you own or control." (Permitted Use and Restrictions, License Grant)
- Source: https://trajectdata.com/traject-data-terms-of-service/
- Also: "The Account API takes a single parameter, the api_key to retrieve account information from." (Account API, Parameters) — https://docs.trajectdata.com/scaleserp/account-api
- Note: Scale SERP’s product page and docs link to Traject’s ScraperAPI-branded terms, which limit use to devices the customer controls and bar account sharing. The same product key can retrieve account information, so the cautious verdict treats handing it to a hosted relay as sharing access.

### scrapecreators — allowed
- Quote: "Paste API Key" (n8n Integration, Credentials)
- Source: https://docs.scrapecreators.com/integrations/n8n/
- Also: "Keep your API key secure" (§03, Account requirements) — https://scrapecreators.com/terms
- Note: ScrapeCreators tells users to put the key into an n8n credential. Its terms require key security and make the customer responsible for account activity.

### scrapedo — allowed
- Quote: "Set Label to Default and paste your Scrape.do token from your dashboard into API Token." (Salesforce integration, Add Your API Token)
- Source: https://scrape.do/documentation/integrations/salesforce/
- Also: "You are responsible for maintaining the confidentiality of your account and password" (Accounts) — https://scrape.do/terms-of-use/
- Note: Scrape.do documents installing its API token in Salesforce. The terms address account and password confidentiality and do not expressly prohibit entering an API token in an integration.

### scrapegraphai — allowed
- Quote: "Add a new ScrapeGraphAI API credential and paste your API key." (n8n, Credentials)
- Source: https://docs.scrapegraphai.com/integrations/n8n
- Also: "You must not share them publicly, embed them in client-side code, or allow unauthorized users to access them." (§6, API Access, Rate Limits, and Security) — https://scrapegraphai.com/terms
- Note: The n8n guide shows private credential entry. The terms require the customer to keep control of who can use the key.

### scraperapi — restricted
- Quote: "protect the login details of your account and prevent any third parties from using your account." (§4.4.1, Registration and User Account)
- Source: https://www.scraperapi.com/terms/
- Also: "Credential for Bearer Auth: Enter your ScraperAPI API key as a Bearer Token." (n8n Integration) — https://docs.scraperapi.com/integrations/automation-and-workflow-integrations/n8n-integration
- Note: ScraperAPI documents its n8n connection, while the terms bar broader third-party account use. Confirm whether an independent hosted relay qualifies as a permitted integration.

### scrapingant — allowed
- Quote: "Share the key only with services you trust, and reset it when you stop using one." (Reset (rotate) your API key, Keep your API key safe)
- Source: https://docs.scrapingant.com/api-key-security
- Also: "Paste your API key and save" (n8n Integration, Credentials setup) — https://docs.scrapingant.com/n8n-integration
- Note: ScrapingAnt distinguishes API keys that users may share from account access. Its terms §5 protect the account and password, and its API docs expressly contemplate sharing a key with trusted services.

### scrapingbee — restricted
- Quote: "The Services are limited to an individual use by the User as part of their professional activities." (§6, Conditions of Use of the Services)
- Source: https://www.scrapingbee.com/terms-and-conditions/
- Also: "Paste your ScrapingBee API key into the credentials field, then click Save." (Make, Setup) — https://www.scrapingbee.com/documentation/make/
- Note: The Make guide expressly documents a hosted key integration. Section 4 otherwise governs delegated access through invited Subsidiary Users who accept the agreement, so an independent relay needs clarification.

### scrapingdog — allowed
- Quote: "The MCP server reads your key from the SCRAPINGDOG_API_KEY environment variable" (SDKs & MCP Server, Is my API key exposed to the AI model when using the MCP server?)
- Source: https://www.scrapingdog.com/sdks/
- Also: "Integrate Scrapingdog with your n8n seamlessly." (Integrations, n8n) — https://www.scrapingdog.com/integration/
- Note: Scrapingdog documents key-based use through MCP clients and lists an n8n integration. The published terms contain no API key-sharing clause.

### screenshotone — restricted
- Quote: "you do not expose the Service or API credentials directly to third parties;" (Terms of Service, License)
- Source: https://screenshotone.com/terms-of-service/
- Also: "To create a connection, paste your ScreenshotOne access key, which you can find in the dashboard." (Power Automate) — https://screenshotone.com/integrations/power-automate/
- Note: ScreenshotOne documents giving the key to an independently maintained connector. Its license restricts direct third-party access and requires written permission for a substantially similar standalone service, so confirm how the relay fits.

### search1api — allowed
- Quote: "Create a Search1API API credential and paste your key there." (n8n integration)
- Source: https://s1.dev/integrations/n8n
- Note: Search1API documents putting its key into n8n’s credential store. The public Terms and Conditions linked from its site address website use and contain no API key clause.

### searchapi — silent
- Quote: "You are responsible for maintaining the security of your account and password." (Account Terms)
- Source: https://www.searchapi.io/legal/terms
- Also: "For agents without OAuth, or for scripts and servers. Send your integration's token in this header." (MCP Server Documentation, Authentication) — https://www.searchapi.io/integrations/mcp
- Note: SearchApi documents delegated MCP access through OAuth or an integration token distinct from the main API key. The account terms leave raw API key sharing unaddressed.

### serpapi — allowed
- Quote: "Then you'll need to create a credential in n8n for SerpApi." (n8n integration, Credentials)
- Source: https://serpapi.com/integrations/n8n
- Also: "Claude Code asks for your API key during the install and stores it securely in your system's credential store." (Web Search API for Claude, Set up in Claude Code) — https://serpapi.com/integrations/claude
- Note: SerpApi documents using customer keys in n8n and Claude Code. The public terms restrict resale or exploitation of access and contain no express prohibition on private key entry into an integration.

### serply — allowed
- Quote: "add it to Claude, Cursor, or any MCP-compatible client with your API key and the model can search and fetch pages as tool calls." (Can I use this from an MCP client?)
- Source: https://www.serply.io/
- Note: Serply documents supplying the customer key to third-party MCP clients and charging the same credits as a REST request. The signup terms describe use of the Site and give no separate rule for API key delegation.

### skrapp — forbidden
- Quote: "This key is confidential and must not be shared with third parties." (Email Finder API, §3 Authentication & Access)
- Source: https://support.skrapp.io/hc/en-us/articles/360019083777-Email-Finder-API
- Also: “Scripts and in-house agents use your API key from your integrations page.” — https://skrapp.io/mcp
- Note: Skrapp explicitly bars sharing the REST key with third parties. Its hosted MCP instructions use OAuth for third-party connectors and reserve the raw key for scripts and in-house agents.

### sociavault — allowed
- Quote: "The hosted server bills usage to your account, so every request must carry your SociaVault API key." (Hosted server, Authentication)
- Source: https://docs.sociavault.com/mcp-server
- Also: “Maintain the security of your account credentials” — https://sociavault.com/terms
- Note: The MCP guide shows how to configure third-party clients, including ChatGPT, with the customer's key. The terms require credential security.

### societeinfo — restricted
- Quote: "Le Client s’interdit de divulguer les Informations Confidentielles à des Tiers ou permettre l’accès à celles-ci sans l’accord préalable, exprès, spécial et écrit du Prestataire." (§20.4, Confidentialité)
- Source: https://societeinfo.com/cgv-cgu
- Also: “Connection : Nous entrons notre clé API” — https://tutoriels.societeinfo.com/knowledge/comment-rechercher-des-contacts-automatiquement-avec-make
- Note: Societeinfo documents key entry into its Make module, and §7.8 carves API access out of its rule on personal login credentials. The general confidentiality clause still requires prior express, specific written consent for disclosures of confidential information, so confirm whether it covers API keys supplied to this relay.

### tavily — restricted
- Quote: "and may not be used by any third party without Tavily’s prior written consent." (§2, Order Form and Right to Use the Services)
- Source: https://www.tavily.com/terms
- Also: “Enter your Tavily API key to connect your account.” — https://help.tavily.com/articles/8603494007-connecting-tavily-to-n8n
- Note: The terms restrict sharing the API and Agent Key and require written consent for third-party use. Tavily documents n8n as a supported integration, and the scope of consent for agentsrouter.io needs confirmation.

### telnyx — restricted
- Quote: "protecting and securing Customer’s passwords and API keys from being disclosed to or accessed by third or other unauthorized parties." (§11.16)
- Source: https://telnyx.com/terms-and-conditions-of-service
- Also: “Input your Telnyx API V2 Key.” — https://support.telnyx.com/en/articles/3723768-zapier-forward-texts-to-email
- Note: The terms recognize agents acting on the customer's behalf and also restrict disclosure of keys. The Zapier instructions establish a supported use, while authorization for this relay needs confirmation.

### thecompaniesapi — silent
- Quote: "Your API tokens carry many privileges, so keep them secure!" (Authentication)
- Source: https://www.thecompaniesapi.com/api/authentication
- Also: “You may only access and utilise the Site, Service and Data for your internal business purposes only” — https://www.thecompaniesapi.com/product/terms
- Note: The terms limit use to internal business purposes and restrict certain proxy-account registrations in §5.1. The published material does not address a service using an existing customer's API token on that customer's behalf.

### theirstack — forbidden
- Quote: "Sharing login credentials, account access, API keys, or other access methods with any person who is not an Authorized User" (§4.3, Authorized Uses and Restrictions)
- Source: https://theirstack.com/en/docs/legal/terms-and-conditions
- Also: “This copies a fully configured N8N HTTP Request node to your clipboard — including your API key, headers, and search filters.” — https://theirstack.com/en/docs/integrations/n8n
- Note: Authorized Users are individual employees or contractors added to the team. TheirStack documents n8n, but §4.5 specifically describes relaying requests from the customer's own product with the key kept undisclosed.

### tinyfish — allowed
- Quote: "Click Credentials > New Credential and select TinyFish Web Agent API. Paste your API key and click Save." (Create your TinyFish credentials)
- Source: https://docs.tinyfish.ai/integrations/n8n
- Also: “This license does not include the right to sublicense, resell, or otherwise transfer the Services or any portion thereof to any third party.” — https://www.tinyfish.ai/terms
- Note: TinyFish documents using a customer key in n8n credentials. The service license limits access to the customer's internal business or personal use.

### trestle — allowed
- Quote: "Customers sign up for a Trestle API key and integrate it directly into Zapier." (Bring Your Own API Key)
- Source: https://trestleiq.com/zapier-partner/
- Also: “For example, Users may include employees, contractors, and agents of Customer.” — https://trestleiq.com/terms-of-service/
- Note: Trestle expressly documents giving Zapier a customer API key. Product access and permitted data uses can depend on the customer's order or agreement.

### valueserp — forbidden
- Quote: "You may not share your account with, or disclose your password to, anyone else." (§4, User Accounts and Security)
- Source: https://trajectdata.com/traject-data-terms-of-service/
- Also: “The only required parameters are api_key (sign up for free to get an API key) and q (your search query).” — https://docs.trajectdata.com/valueserp/search-api/overview
- Note: VALUE SERP's docs link to these Traject Data terms, which bar account sharing and limit use to a device the customer owns or controls. The terms are branded ScraperAPI and omit a key-specific rule, so confirm their application to VALUE SERP with Traject Data.

### valyu — allowed
- Quote: "API Key: Paste your Valyu API key from Step 1" (Step 3: Set Up Your Credentials)
- Source: https://docs.valyu.ai/integrations/n8n
- Also: “maintaining the confidentiality of your API keys” — https://www.valyu.ai/valyu-platform-service-agreement
- Note: Valyu documents entering a customer key into the n8n credential. Its Platform Service Agreement makes the customer responsible for keeping the key confidential and for all usage under it.

### webscrapingapi — forbidden
- Quote: "You may not disclose Your credentials to any other party." (Services and Data, Use of the WebScrapingAPI API)
- Source: https://www.webscrapingapi.com/legal/terms-of-service
- Note: The API-specific terms expressly bar credential disclosure. The provider's indexed terms returned the clause even though opening the URL directly through the web tool failed.

### x — forbidden
- Quote: "will not make available to any third party any token, key, password, or other login credentials to the X API." (§III.G, Security)
- Source: https://docs.x.com/developer-terms/agreement
- Note: The Developer Agreement explicitly prohibits making API credentials available to third parties.

### yelp — forbidden
- Quote: "Please keep the API Key to yourself since it is the credential for your call to Yelp's API." (Create an app on Yelp's Developers site)
- Source: https://docs.developer.yelp.com/docs/places-authentication
- Note: The Places API's authentication docs direct customers to keep the private key to themselves. The API Terms of Use page was inaccessible, so the verdict relies on that explicit instruction.

### you — restricted
- Quote: "on a standalone, pass-through, proxy, or gateway basis, other than as an integral part of the Customer Applications" (§2(b)(xii), Use Restrictions)
- Source: https://you.com/msa
- Also: “When prompted, enter your You.com API key.” — https://you.com/docs/integrations/zapier
- Note: The MSA recognizes key-authenticated tools acting for customers and makes customers responsible for their safeguards. Its proxy clause limits standalone access, and the AUP requires prior written consent for standalone API or service-bureau offerings. [You.com Acceptable Use Policy](https://you.com/aup)

### zenrows — restricted
- Quote: "without allowing third-parties to use their account; without obtaining economic benefits from the use of their account or its disclosure to third-parties." (§9.1, Obligations of the Client concerning his account and access credentials)
- Source: https://www.zenrows.com/legal/terms
- Also: “Add your API key as a credential, and everyone on the instance can use it.” — https://www.zenrows.com/integrations/n8n
- Note: Zenrows documents key entry into its n8n node, including on n8n Cloud. The terms restrict third-party account use, so confirm whether the provider treats this relay as a permitted integration.

### zerobounce-eu — restricted
- Quote: "External API usage requires prior approval" (External API Usage)
- Source: https://www.zerobounce.net/docs/email-validation-api-quickstart/v2-getting-started
- Also: “This is an endpoint where validations and other interactions only occur within the European Union (EU).” — https://www.zerobounce.net/docs/api-dashboard/api-endpoints
- Note: The EU endpoint is a regional option for the same API. The published external-use policy requires approval and a minimum commitment and gives no EU exception.

### zerobounce — restricted
- Quote: "External API usage requires prior approval and is subject to additional commercial requirements, including a minimum commitment." (External API Usage)
- Source: https://www.zerobounce.net/docs/email-validation-api-quickstart/v2-getting-started
- Also: “Copy the value for the key you want to use with the Zapier integration and continue to the next step.” — https://www.zerobounce.net/docs/api-integrations/zapier
- Note: ZeroBounce documents key entry into Zapier, while external use in other products requires prior approval, a minimum commitment, and review of the implementation.


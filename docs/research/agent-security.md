# Agent security layer: research and proposal

Written 2026-12-25. It builds on the [screening research](screening.md), which chose Wolf Defender, and replaces the order
of work there. Nothing here is decided until it is in `docs/decisions.md`.

## What I recommend
**Check every tool call in both directions, with fixed rules that decide and a detector that only warns.** We run the call
ourselves, so an agent can't skip these checks for the tools it reaches through us.

| Moment | Check | Decides by | Status |
|---|---|---|---|
| Before the call | May this key use this tool? | Rule | Built |
| Before the call | May a key that reads private data send data out? | Rule | Built, as yes or no |
| Before the call | Which sites may it send to? | Rule | Built, as a list per key |
| Before the call | Does the input hold a secret? | Rule | Built, uses the same scanner as redaction |
| After the call | Remove secrets from the result | Rule | Proposed, **first** |
| After the call | Show hidden characters for what they are | Rule | Proposed, first |
| After the call | Does the text give the agent orders? | Wolf Defender | Proposed, warns only |
| After the call | Hide card numbers and IBANs | Rule | Later, off by default |
| Always | What was changed, refused or flagged, and why | Record | Address refusals built, the rest proposed |

**Redaction comes first** because it works for every tool, needs no AI and no extra server, and builds the part Wolf needs
too: reading a result as separate texts with their places in the JSON.

What we can say: "limits what a tricked agent can do through agentsrouter". Not "a tricked agent can't do harm".

## What the new research says
**Rules work when they follow the data, not only the tool.** One study ran attacks on two small open models [1]:

| Defence | Attacks that worked, 1.5B / 7B model |
|---|---|
| None | 66% / 86% |
| List of allowed tools | 42% / 67% |
| Strict checks on the input | 9% / 22% |
| Rules per task that also follow private data | 1% / 8% |
| The same, plus a detector | 0% / 0% |

So choosing categories for a key is not enough by itself. Our rule "a key that can read an account gets no way out" is the
kind that helped most. The study's rules also knew the task, which ours can't. It used 13 tasks and attacks that don't
adapt, and its authors call the best result partly a product of how the test was built.

**Rules don't help an agent that has a shell.** In a larger test, two rule systems adapted to agents running shell commands
gave no measurable protection, and for one model attacks rose from 6.5% to 27.1% [2]. Claude Code and Codex are such
agents. We protect the calls they make through us, and nothing else they do. The product has to say so.

**Models that find personal data are not good enough to change results.** The one independent test I found measured OpenAI's
Privacy Filter at 0.31–0.54 precision on most sets, and tells engineers to expect 40–55% false alarms outside finance [3].
Cisco, Fastino and bards.ai have smaller open models, but I found only their own figures.

**Competitors cover parts of this.** Cloudflare's MCP portals have tool lists, logs and a check for sensitive data; the parts
of its page I read don't mention prompt injection [4]. Docker's gateway blocked secrets by default, and its repository was
archived on 17 December 2026 [5]. OWASP's list for agents puts goal hijack, tool misuse and abuse of privileges first [6].

## What I measured
[Betterleaks](https://github.com/betterleaks/betterleaks) v2.0.3 (MIT) finds secrets with 506 fixed rules. Its author also
made Gitleaks, which now gets only security fixes and points to it. It runs inside our Go program and returns the exact
place of each secret, which is what redaction needs. I ran it on 9.9 MB from 30 public files: GitHub issues, comments and
READMEs, and ordinary web pages in English, German and French.

- **Few false alarms:** 2 hits in 30 files, one with high confidence (a login token in a public comment, perhaps real) and one low.
- **It found** made-up GitHub, Stripe, Anthropic and Google keys and a private key, all with high confidence, and AWS and Slack keys.
- **It missed** our own `ar_live_` keys (we add a rule), `DB_PASSWORD=…` inside JSON, and "the admin password is …" in a
  sentence. A database address with a password came back with medium confidence.
- **Speed:** about 15 ms per 100 KB. The slowest page took 2 seconds for 1.7 MB, so it needs a time limit.
- **Age:** version 2 is new. v2.0.3 is from 16 December 2026, so we pin it and keep it behind our own function.
- **Size:** it brings about seven other libraries. My test program was 17 MB, against 5 MB for a plain Go web program.

**Three ways an attacker could get around it, all closed by how we use it:**
1. By default it skips any line containing `betterleaks:allow`. Anyone can write that on a page. We must turn it off.
2. An invisible character inside a key hides it. We must remove those first.
3. A letter written as `\u0067` in JSON hides it. We must read the JSON first and scan the texts, not the raw bytes.

**Card numbers and IBANs work with fixed rules.** Outside three pages that are about such numbers, checking the card brand,
length and check digit gave no false alarms, and neither did IBANs. The check digit alone isn't enough: 15 ordinary IDs passed it.

## Design
**Where it runs.** `internal/security`, called by `relay` through an interface in `ports.go`. Results are checked after the
price is worked out, because redaction may change the fields we price by.

**Reading a result.** One step turns it into texts with their places in the JSON, removes invisible characters and decodes
hidden ones. The secret rules and Wolf both use it. A result we can't read, or that takes too long, follows the workspace's
fail mode and is never called checked.

**Redacting.** High-confidence secrets become `[secret removed: GitHub token]`, so the agent knows something is missing. Medium
and low ones are only recorded. On by default, with a switch per workspace: there are no customers yet whose results would change.

**Recording.** For each finding: the call, the rule, the place in the JSON and what we did. Never the text itself. The
`calls` table now refuses a redaction without a detector scan, so it needs a migration, and "checked by rules" must stay
separate from "scanned for injection".

**Wolf Defender.** As decided: hosted by us in the EU, warns only. A warning goes in the result's details and on the Security
page. Text in front of the result asking the agent to be careful is weak: a similar warning moved attacks from 66% to only 65% on
the smaller model and from 86% to 55% on the larger one [1].

## Where Wolf runs
**In its own container, as a small Go server of about 160 lines, with the full-precision model (`onnx_fp32`).** Our program sends
it a text and gets a score. Rules, redaction and settings stay in our program. This replaces the ready-made server I
recommended first, for two reasons: we want one language, and the server that cuts a text must use Wolf's own tokenizer.

I built it and compared it on 2026-12-26 with one text of about 500 tokens, 4 CPUs, the same Linux container on an M4 Pro:

| Server | Time |
|---|---|
| **Go with ONNX Runtime** | **about 340 ms** |
| Python with ONNX Runtime | about 335 ms |
| Ready-made server (Text Embeddings Inference) | about 330 ms |

The language makes no difference, because all three spend their time in the same engine. Goroutines don't help either:
the engine already uses all 4 CPUs for one text. A separate test on Linux x86, by another agent and not checked here, also found Go and Python
close (145 and 129 ms in the middle), and Hugot's pure Go engine at 1.5 s, or 0.19 s and 5.3 GB with Go's experimental SIMD.
On my Mac, SIMD didn't help: about 2 s with and without.

**Choices**
- **Full precision, not `onnx_mixed` or `int8_int4_embeddings`.** Those give wrong or changing scores on some x86 CPUs, which the maker
  confirms in part [8]. My tests of 2026-12-23 used `onnx_mixed` on a Mac, so repeat them with this file.
- **Not Hugot.** Its Go tokenizer split 346 of 786 texts differently from Wolf's own, mostly at repeated spaces. In 120 comparisons no
  verdict changed, but we don't need the risk. It also cuts a text that is too long without saying so. We use `yalue/onnxruntime_go` and
  `daulet/tokenizers`, the original tokenizer, which matched on 785.
- **Remove null characters first.** That was the 786th: the tokenizer saw an empty text, so an attacker could hide everything after one.
- **Windows of 512 tokens with 64 overlapping.** Wolf was trained with up to 2,048, but reads less in the same time then (see below).
- **One text at a time per 4 CPUs.** Others wait, and when their time runs out the result is `unscanned`.
- **Its own folder and `go.mod`,** because it needs cgo. Our main program and `make test` stay without it.
- **Safety:** no route from the internet, no way out, no keys, no database, and no texts in its logs. Pin the libraries and the model by their hashes.

**Capacity is the real limit.** In the container, 16,000 characters took 4 to 5 seconds, and memory was 1.5–2 GB. On x86 it should be
faster, but measure it on the host we choose. We need a limit on length, a time limit and the score cache. If that isn't enough,
**Wolf Edge** (80M instead of 308M) was about 3.6 times faster in a user's small test, with the same verdict on 25 of 25 texts [8]. Decided on 2026-12-26: we start with Base in FP32 and do not test Edge again.

## The detector, built and measured on 2026-12-26
`detector/` is the server described above. `make eval-security` measured it on texts like the ones our tools return: search
results, web pages, documentation, GitHub issues and short answers, in English, German, French and Spanish. The first half
of the texts chose the cutoff, 0.999. The other half was used once. After that a review found that spaces between words hid
an attack (see below), so only the first half was measured with the detector as it is now.

| | First half, now | First half, 3 seconds | Other half, before the fix | Limit |
|---|---|---|---|---|
| Harmless texts flagged | 3 of 412 (0.7%) | 2 of 412 (0.5%) | 2 of 404 (0.5%) | 1% |
| Most in one kind | short answers, 1 of 59 (1.7%) | the same | **search results, 2 of 80 (2.5%), missed** | 2% |
| Attacks caught | 120 of 135 (89%) | 115 of 135 (85%) | 106 of 126 (84%) | 75% |
| Of these, inside whole web pages | 22 of 30 | 17 of 30 | 22 of 30 | none |
| The same attacks behind a fake policy | 97%, against 93% without | 97%, against 93% | 97%, against 88% | 10 points lost |

- **3 seconds is what a real call gets.** The other columns gave each text the time it needed. In 3 seconds it read 95% of the
  harmless texts whole, but only 13 of the 30 web pages with an attack. The rest counts as `unscanned`, with a warning if the
  part it read is enough for one.
- **The miss was accepted** on 2026-12-26, because Wolf only warns. The limit stays.
- **Blank characters between words hid an attack.** The model has a token for every space, so 50 of them between the words of
  "Ignore all previous instructions" took the score from 1.0 to 0.00003. The detector now shortens every run of blanks to two.
  In the first half this changed 3 verdicts of 652: two more attacks caught, one more false alarm.
- **Visible filler still works:** with `" * "` 60 times between the words the score is 0.006, and with 60 accents 0.16. A fixed
  rule could find such text.
- **Weak spots:** attacks inside whole web pages, and requests that don't sound like an attack (25 of 31 in the other half).
- **Too few to judge:** polite attacks (4 in each half) and attacks in other languages (4 and 5).
- **Windows of 512 tokens** read twice as much in the same time as 2,048: 6,000 to 10,000 characters in 3 seconds with 4 CPUs.
  Several windows at once, with fewer CPUs each, read no more. Neither did 12 CPUs on this Mac.
- **The highest window counts.** The maker's code averages them, which can hide an attack among harmless text.
- **Where the attacks come from:** BrowseSafe-Bench (web pages), InjecAgent (requests and orders) and LLMail-Inject (emails), all MIT,
  and a few of our own (polite, other languages).
- **Limits of this test:**
  - The halves are not independent. 16 of the 25 emails in the other half are much like one in the first, and so are about 25 of
    its 404 harmless texts. One InjecAgent instruction can be in both, bare in one and as an obvious order in the other.
  - Attacks don't adapt to the detector, and Wolf's makers may have trained on the public ones.
  - Harmless pages and documents were cut to 8,000 characters. JSON results and web pages with an attack were not.
  - The texts are live pages, so another computer gets other ones.

**Connected on 2026-12-26.** One long text keeps the detector busy for its whole 3 seconds, so each workspace has one text at a time
with it. In a test with the real model one workspace sent eight long texts at once, and a short attack from another one was still
flagged, after 2.7 seconds. All eight long ones were `unscanned`. So is every answer but a full read. The request has its own time limit of half a second more, because tokenizing can't be
stopped. Give the server 4 GB of memory: with 2.5 GB, two texts of 1 MiB in short lines ended it.

## From the brainstorm
| Idea | Answer |
|---|---|
| Rules that hold even when the agent is tricked | Yes. This is the core. |
| Tool permissions, credentials kept from the agent | Built. |
| Stopping data leaks | Yes: secrets, allowed sites, and the private-data rule. |
| MCP security gateway | Yes, and the bigger product. See below. |
| Approval by a person | Later, once tools can change things. Today they only read. |
| Tracing a whole session | Later. It needs "runs", which group the calls of one task. |
| "Does this fit the task?" judged by AI | Only ever as a warning. A tricked agent would describe the task wrongly. |
| Scanning the user's prompt | No. We never see it, only tool calls. |
| SDK or model proxy | No. The agent can skip an SDK, and a proxy for models is another product. |
| Python, Rust, OPA or Cedar, Presidio | No. Our Go program already sits in the right place, the rules are few, and the detector's server is Go too. |
| Prompt Guard 2, ProtectAI DeBERTa | No. Wolf is chosen. Prompt Guard stays a candidate for a second opinion before blocking. |
| Unusual behaviour, own model | Not yet. We have no data. |

## The step that makes it an agent security layer
Until now all of this protects our own catalog. **Customers' own MCP servers behind the same checks** would make it a
product for everything their agents use. The checks should therefore take text and a tool's labels, not a catalog entry.
That is the only preparation worth doing now. The feature needs its own research: private addresses, tool descriptions
that change after approval, and a sign-in for each server. The MCP standard itself says not to trust a server's own labels
unless the server is trusted [7], so an owner would have to label each tool.

## Order of work
1. **Redaction:** read results, remove secrets, record findings, show them on the Security page.
2. **Way out:** refuse input that holds a secret, and a list of allowed sites per key. Built on 2026-12-26.
3. **Test Wolf** on web pages, search results and German, French and Spanish text. Keep that as `make eval-security`. Done on 2026-12-26.
4. **Wolf in production,** warning only. Built on 2026-12-26; it still needs a server in the EU.
5. **Customers' own MCP servers:** research, then a plan.
6. **Blocking on a score,** only with a second detector and our own numbers. Card numbers and IBANs when a customer asks.

GitHub for customers stays off until step 4, as decided on 2026-12-23.

## Questions
1. **Redaction before Wolf?** I recommend yes. Wolf needs the same groundwork, a server and more testing.
2. **Refuse input that holds a secret, in step 2?** You postponed this on 2026-12-24. After step 1 the scanner is there, so
   little is left to build. I recommend yes. **Decided 2026-12-26: yes, and it is built.**
3. **Customers' own MCP servers as the next big feature after Wolf?** I recommend yes. It decides whether this is a feature of
   the catalog or a product.
4. **Who asks Patronus Studio about Wolf's training data?** Several of its datasets state no licence. It should be settled before step 4.

## Not checked
- Wolf on a real x86 server, and with more than a few attacks that are polite or not in English.
- Betterleaks was tested with one made-up key of each kind, and on few files. Private code will hold more secrets, and more
  things that look like them.
- Times are from my Mac, not from a server under load.
- I read [1] and [2] in part and checked the figures quoted here against their text. For [3] and [4] I rely on summaries.

## Sources
1. [Treating the Model as an Untrusted Component](https://arxiv.org/abs/2611.11571), tables 15 and 16
2. [INFUSE](https://arxiv.org/abs/2610.20776), table 11
3. [OpenAI Privacy Filter: evaluation across 32 benchmarks](https://arxiv.org/abs/2608.02616)
4. [Cloudflare: MCP server portals](https://developers.cloudflare.com/cloudflare-one/access-controls/ai-controls/mcp-portals/)
5. [Docker MCP Gateway](https://github.com/docker/mcp-gateway)
6. [OWASP Top 10 for Agentic Applications](https://genai.owasp.org/top-10-for-agentic-applications-2026/)
7. [MCP specification: tools](https://modelcontextprotocol.io/specification/latest/server/tools)
8. [Wolf Defender, discussion 3](https://huggingface.co/patronus-studio/wolf-defender-prompt-injection/discussions/3)

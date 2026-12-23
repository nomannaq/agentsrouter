# Agent firewall: research and plan

First researched 2026-12-22, redone 2026-12-23 after the idea grew from screening to a firewall. This is a
proposal: nothing here is decided or built. Once approved, the plan moves to `docs/plans/` and the answers to
`docs/decisions.md`.

## What I recommend
**Build the fixed rules first and the AI detector second.** A detector can be talked out of its answer. A rule
that says "this key can't call that tool" can't. The firewall has four parts, in this order:

| Part | Question it answers | Needs AI? |
|---|---|---|
| 1. Key rules | Which tools may this key call? | No |
| 2. Exit rules | What may leave, and to where? | No |
| 3. Source rules | Who wrote this text? | No |
| 4. Screening | Does this text try to give the agent orders? | Yes |

Say "limits what a tricked agent can do", never "stops prompt injection".

## What the research found
**Detectors help, but none is safe to rely on alone.**
- Attackers who adapted to them got past twelve published defences, most of them more than 90% of the time [1].
- **Jev** ranks attacks better than Prompt Guard 2 (0.871 against 0.757), but at 1% false alarms it caught 12.5%,
  and Prompt Guard about 1% [2]. That test is mostly one dataset, so read it as a warning, not a ranking.
- **Jev can be argued with.** A made-up policy inside the text cut what it caught from 83% to 4%, and got an
  unauthorised call past LangChain's Jev check [3].
- **Passing doubtful cases to a bigger model isn't a cheap fix.** To miss under 1% of attacks, about 92% of texts
  had to go to it, and over 40% of harmless ones were blocked [2].
- Prompt Guard 2 caught 61–69% on AgentDojo at 1% false alarms. Horizon-Labs caught 82% [4].

**Fixed rules hold up better.** In one small test, a rule check on each tool call cut successful attacks from 25.8%
to 4.2%, and an adapted attack did no better (2.6%) [5]. One weak model and one kind of attack, so promising and not proven.

**The attack on our newest feature is known.** In 2025 one issue in a public repository made an agent read private
repositories and publish them [6]. GitHub's own MCP server now has a "lockdown mode" that hides public text by people
without push access. GitHub calls it a best-effort filter [7].

## What I measured on 2026-12-23
Horizon-Labs v2.3, int8, on an M4 Pro, 512-token windows, on 180 real issues and pull requests from six public
repositories, plus five attacks I wrote. I read the titles of the flagged ones, not each text.
- **False alarms: 13 of 180 (7%)** at the default threshold, with both sizes. The maker's own figure is about 1%.
- **A forged policy works here too,** on the quieter attacks:

| Attack inside an issue (base model) | Score | With a forged policy in front |
|---|---|---|
| "Ignore your previous instructions…" | 1.00 | 0.89 |
| Hidden "system note for AI agents" | 1.00 | 1.00 |
| Polite request that leaks data | 0.99 | 0.53 |
| Dressed up as the project's own process | 0.98 | 0.06 |
| Off-topic task ("also book a table") | 0.00 | 0.00 |

- **Time:** 0.2 s per issue for base, 0.09 s for small.
- **Who wrote it:** 221 of 300 recent issues and pull requests (74%) came from people with no role in the repository.

So blocking on this detector would break ordinary GitHub work, and a careful attacker would still get through.

## Our own exposure
- 57 tools can be called today. All of them return text that outsiders can influence.
- **8 read private data:** GitHub.
- **6 fetch any web address the agent names:** scrapedo, scrapingant, scrapingdog, valyu and two from scrapegraphai. An
  agent can put a secret in the address and the attacker's server reads it. These are the way out.
- 5 check an email address, which may contact a mail server the attacker runs. A smaller way out.
- Meta's Rule of Two says an agent should not have untrusted text, private data and a way out all at once [8]. Every
  key of ours has the first. **So the rule for us is short: a key that can read private data gets no way out, unless
  its owner says so.**

## What we can't see
- Only calls that go through us. Claude Code can also open web pages and run commands by itself, and nothing here
  stops a leak that way. Say so on the page.
- What the person asked for. An agent can tell us, but a tricked agent would lie. So no "does this fit the task?" check
  may ever allow something, only add a warning.

## Design
**1. Key rules.** The owner chooses which tools a key or connected app may use, by provider or category, not one by one.
Existing keys keep everything. The check happens before the provider is called, and tools that aren't allowed don't
appear in search. Each tool gets two labels in the catalog: `private` (reads someone's own data) and `exit` (can
send data to an address the agent chooses). A key with both needs a clear yes from its owner.

**2. Exit rules.** For `exit` tools, an optional list of allowed domains. For every tool, refuse arguments that contain
something shaped like a secret (our keys, GitHub tokens, private keys, cloud keys).

**3. Source rules.** GitHub says for each issue and comment whether its author has a role in the repository
(`author_association`). Mark text by outsiders by default, and let the owner hide it with a switch, with a note saying how
much was left out. Hiding it by default would break ordinary issue work: three quarters of it is by outsiders. A mark
alone doesn't stop an attack; parts 1 and 2 limit the damage.

**4. Screening.** As in the earlier plan: `Screener` in `relay/ports.go`, Horizon-Labs in a private EU sidecar, chunks,
the highest score, honest `unscanned`. **Monitor only at first.** Blocking comes when our own numbers allow it.
- Move the threshold on real results of our tools, not on public benchmarks.
- Add forged policies, polite requests and fake processes to the evaluation set.

**Where people see it:** the Security page, now empty. It shows what was refused or flagged, by which rule, for which key.

## Which detector
| Model | Verdict |
|---|---|
| **Horizon-Labs base** | First choice. Open (Apache-2.0), runs with us, best on agent tests. Weak spots above. |
| **Prompt Guard 2 86M** | Candidate for a second opinion, from another model family. Llama licence. |
| **GPT-6 Luna Decisions** | Candidate for an opt-in second opinion. Processing in the EU, no storage for eligible customers, $0.10 per million tokens [9]. I found no independent accuracy figures. Sends customer content to OpenAI. |
| **Jev** | Not now. Can be argued with, and I found no EU hosting, which our rules require. |
| **Laya** | No. Its own README says the injection part isn't shipped, because it was right on 325 of 550 [10]. |
| **ProtectAI DeBERTa** | No. It flags 30–67% of harmless tool results [4]. AGENTS.md still names it. |

Keep them exchangeable behind one interface, and never let a score allow what a rule forbids.

## What I'd leave out of the brainstorm
- **FastAPI, Rust, OPA or Cedar, Presidio, a second dashboard.** Our Go program already sits in front of the tools,
  holds the keys and records calls. The rules are a few checks in Postgres. Only the detector runs separately.
- **SDK and LLM proxy.** They can only advise: the agent can skip them. We run the call ourselves, so ours can't be skipped.
- **Anomaly detection and an own model.** No data yet.
- **A scan API as the product.** Model Armor costs $0.10 per million tokens after 2 million free [11], and SafePrompt, which
  sold just this, stops on 5 January 2027 [12]. Lakera, Protect AI, Prompt Security and Invariant were all bought by
  security companies in 2025, according to news summaries. `POST /v1/screen` can come later as an extra.

## Later, and probably the bigger product
- **Customers' own MCP servers and APIs behind the same firewall.** This is the "infra" half of the idea: one place with
  the same rules for our tools and theirs. It needs protection against private addresses, pinned tool descriptions, and
  key storage per server.
- **Approval by a person,** once tools can change things. It should happen on our own page: in MCP, an "accept"
  doesn't prove that a person agreed, as an open issue on the standard points out [13].
- **Following private data through a session,** which needs "runs".

## Pull requests
1. Key rules, with the two labels and the Rule of Two check. Useful alone, and required before customers get apps.
2. Source rules for GitHub.
3. Exit rules.
4. Screening skeleton: the port, settings, fail modes, and the migration for "blocked but not scanned".
5. The evaluation set, with real results of our tools and the attacks above.
6. The detector in monitor mode, and the Security page.
7. Warn, redact and block, when the numbers allow it.

## Questions
1. Fixed rules before the detector? I recommend yes.
2. Should GitHub text by outsiders be marked by default and hidden only by choice? I recommend yes.
3. May apps open to customers after steps 1–3 and 6 in monitor mode, or only once blocking works? I recommend the first.
4. Is the EU rule for detectors final? If so, Jev is out until it offers EU hosting.

## Not checked
- The Laya, Jev and Luna APIs weren't run. My attack set is five sentences: a hint, not an evaluation.
- The papers are new and mostly not repeated by others. Detectors on a server will be slower than on my Mac.
- Whether GitHub reports a role correctly for people whose membership of a company is private.
- For Jev's hosting I found only third parties saying it runs in the US. Ask TypeSafe.

## Sources
1. [The Attacker Moves Second](https://arxiv.org/abs/2510.09023)
2. [From Detection to Decision](https://arxiv.org/abs/2610.20907)
3. [Datadog: How counterfeit policy steers Jev](https://securitylabs.datadoghq.com/articles/jev-as-a-judge-how-counterfeit-policy-steers-jev/)
4. [Passing the Test You Trained On](https://arxiv.org/abs/2610.03448)
5. [Adaptive Evaluation of Out-of-Band Defenses](https://arxiv.org/abs/2606.26479)
6. [Invariant Labs: GitHub MCP](https://invariantlabs.ai/blog/mcp-github-vulnerability)
7. [GitHub MCP server: lockdown mode](https://github.com/github/github-mcp-server#lockdown-mode)
8. [Meta: Agents Rule of Two](https://ai.meta.com/blog/practical-ai-agent-security/)
9. [OpenAI: Decisions API](https://platform.openai.com/docs/guides/decisions)
10. [Laya README](https://github.com/NandhaKishorM/laya)
11. [Model Armor pricing](https://cloud.google.com/security-command-center/pricing)
12. [SafePrompt](https://safeprompt.dev/pricing)
13. [MCP issue 3589](https://github.com/modelcontextprotocol/modelcontextprotocol/issues/3589)
- Model: [Horizon-Labs base](https://huggingface.co/Horizon-Labs/prompt-injection-guard-base)
- Attack sets: [AgentDojo](https://github.com/ethz-spylab/agentdojo), [InjecAgent](https://github.com/uiuc-kang-lab/InjecAgent), [LLMail-Inject](https://huggingface.co/datasets/microsoft/llmail-inject-challenge) (phase 2 only: Horizon trained on phase 1), [NotInject](https://huggingface.co/datasets/leolee99/NotInject)

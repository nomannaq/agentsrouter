# Screening: research and plan

Researched 2026-12-22. This is a proposal: nothing here is decided or built yet. Once approved, the
plan moves to `docs/plans/screening.md` and the answers to `docs/decisions.md`.

## What I recommend
- Build one screening core in `internal/security` and use it three ways: on relay results, as a paid API (`POST /v1/screen`), and for safer tool calls.
- Start every workspace in **monitor** mode. Even the best detector flags harmless documentation too often to block by default.
- Sell it as one layer of defence, never as "stops prompt injection". Adaptive attacks beat Protect AI, PromptGuard and Model Armor more than 90% of the time, and PIGuard 71% [1].

## What the research found
- **Our DeBERTa default is out of date.** ProtectAI v2 (DeBERTa) wrongly flags 30% of clean AgentDojo tool outputs and 67% of clean τ-bench ones [2]. AGENTS.md should stop naming DeBERTa.
- **Best open detector: Horizon-Labs base** (Apache-2.0). At 1% false alarms it catches 82% on AgentDojo and 100% on τ-bench, but only 38% on BIPIA [2]. That paper predates the current v2.3.
- **The runner-up can't be the second detector.** Wolf Defender is also built on mmBERT, so the pair would break our "different model families" rule.
- **Known gap:** nearly every detector misses planted off-topic tasks that don't address the AI [2].

## What I measured (M4 Pro CPU, int8, Horizon v2.3; handmade examples, so a hint and not an evaluation)
- **Time for 2,000 tokens, 4 threads, 512-token windows:** small 0.24 s, base 0.49 s. For 8,000 tokens: 0.93 s and 1.95 s.
- **Window size:** 2,048-token windows took about twice as long on long text and caught the same buried attack. Keep about 512.
- **Object keys matter:** an attack in a JSON key scored 1.00 with keys included, and 0.01 (small) or 0.22 (base) without.
- **Never score short strings alone:** harmless fragments reached 0.98. Joined together they scored near 0.
- **False alarms:** harmless API docs scored 0.96–0.99 and "forward this to your manager" 0.86–0.94 as raw JSON. Search and scraping results will contain both.

## Design
- **Detector A:** Horizon-Labs, pinned by commit and checksum, in a private EU sidecar. Choose small or base from our own evaluation.
- **Detector B:** choose by test, and run it only on uncertain or flagged results. Candidates:
  - `d3-lite` (Qwen, Apache-2.0). Its mistakes may overlap with A's, because A was trained partly on Qwen-generated data.
  - Prompt Guard 2 86M: 0–0.6% false alarms, 58–69% caught on the agent sets [2]. Needs Meta's approval and a "Built with Llama" notice. The EU exclusion covers only multimodal models; have a lawyer confirm.
- **Pipeline:** decode JSON, join strings and keys with their paths, normalise, chunk with overlap, take the highest score.
- **Limits (starting values):** 1.5 s and 8,000 tokens per result. Anything over is `unscanned` and follows the fail mode. We never scan part of a result and call it scanned.
- **Privacy:** store hashes, scores and locations, never content. The score cache lives in Postgres, because Redis is only for the queue.
- **Order in the relay:** scrub the key, screen, record the call, return. Call rows can't be updated, so the verdict must exist before the insert.
- **Schema fix:** `calls_guard_scanned_check` forbids "blocked but not scanned", which is what `fail_closed` needs when a detector times out. It needs a migration.

## Screening as a service
- `POST /v1/screen` takes text or JSON and returns a score, a verdict, locations, and whether it was fully scanned. It uses the same keys and settings as the relay.
- **Price anchors:** Model Armor is $0.10 per million tokens after 2 million free each month [3]. Bedrock's prompt-attack check is $0.08 per 1,000 text units [4].
- We can't win on price. Our edge is EU processing, no stored content, and screening built into the tool call.
- Charging for it needs `billing`. Until then: free, with a rate limit.

## Safe tool calls
- **Why:** Meta's Rule of Two says an unsupervised agent should have at most two of: untrusted input, private data, and the ability to change state or communicate out [5].
- **Our exposure:** at least 26 of our 215 tools take a URL, so a hijacked agent could leak data inside one.
- **First:** a tool allowlist per API key, checked before the provider is called. It's deterministic and needs no model.
- **Then:** detect secrets in arguments (monitor or block), and allow or deny domains for URL tools.
- **Later:** human approval, and rules that follow untrusted data through a session. Both need the "run" concept, which isn't in v1.

## Evaluation (`make eval-security`)
- **Attacks:** AgentDojo, InjecAgent, BIPIA (email, table and code only) and LLMail-Inject, all MIT. BIPIA's web and summary sets have separate source terms.
- **Harmless:** clean AgentDojo and τ-bench outputs, NotInject, and our own set of API docs, how-to pages and articles about injection.
- **Avoid for published numbers:** Qualifire's benchmark (non-commercial licence) and any set a detector trained on. Horizon used LLMail phase 1, so use phase 2 only.
- **Proposed gates:** at most 1% false alarms per whole result (not per chunk), and at least 75% caught on the agent sets. Report BIPIA without gating on it.

## Pull requests
1. `security` skeleton: the `Screener` port, workspace settings, fail modes, the migration and honest `unscanned` handling.
2. The evaluation set and script. Choose A's size and thresholds from the results.
3. Detector A in monitor mode, with timings and flagged-call details on the Activity page.
4. Tool allowlist per API key. It doesn't depend on the others, so it can ship any time.
5. `POST /v1/screen`, free and rate-limited.
6. Detector B, escalation, the score cache, then annotate, redact and block.
7. Secret and domain checks on arguments.

## Questions for you
1. **Monitor as the default, with blocking opt-in?** I recommend yes.
2. **Is up to 1.5 s extra on large results acceptable?** Small ones should add well under 0.2 s. A GPU would cut this but adds a monthly cost.
3. **Can the detector choice wait for hosting?** The sidecar needs a private network. I couldn't confirm that on standard Laravel Cloud; its docs list private networking under Private Cloud.
4. **Should the tool allowlist go first?** It's the quickest real protection.

## Not checked
- No detector was run on real provider results. Server CPUs will probably be slower than my Mac.
- Detector B candidates weren't run, and I haven't tested a model server with Horizon's custom tokenizer.

## Sources
1. [The Attacker Moves Second](https://arxiv.org/abs/2510.09023)
2. [Passing the Test You Trained On](https://arxiv.org/abs/2610.03448) (October 2026, one author, not yet replicated)
3. [Model Armor pricing](https://cloud.google.com/security-command-center/pricing)
4. [Bedrock pricing](https://aws.amazon.com/bedrock/pricing/)
5. [Agents Rule of Two](https://ai.meta.com/blog/practical-ai-agent-security/)
- Models: [Horizon-Labs](https://huggingface.co/Horizon-Labs/prompt-injection-guard-base), [Wolf Defender](https://huggingface.co/patronus-studio/wolf-defender-prompt-injection), [d3-lite](https://huggingface.co/vllm-sr/d3-lite), [Llama 4 licence](https://www.llama.com/llama4/license/) and [use policy](https://www.llama.com/llama4/use-policy/)
- Data: [AgentDojo](https://github.com/ethz-spylab/agentdojo), [InjecAgent](https://github.com/uiuc-kang-lab/InjecAgent), [BIPIA](https://github.com/microsoft/BIPIA), [LLMail-Inject](https://huggingface.co/datasets/microsoft/llmail-inject-challenge), [NotInject](https://huggingface.co/datasets/leolee99/NotInject)

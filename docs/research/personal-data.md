# Hiding personal data: an idea

Written 2026-12-23. An idea to keep: nothing here is decided, tested with customers or built.

## The idea
Replace names, emails, phone numbers and the like in a tool result before the AI model sees it, for
example with `[email 1]`. When the agent uses `[email 1]` in a later call through us, we put the real
value back, so the provider gets it and the model never does.

## Why
- European companies worry about sending their customers' data to AI models outside the EU.
- It can run in the same step as [prompt-injection screening](screening.md): both read the result before
  the agent does.
- Composio says its built-in checks "do not redact or mask PII"
  ([docs](https://docs.composio.dev/docs/firewall), read 2026-12-23). A customer's own webhook there can.

## What makes it hard
- **Putting values back needs memory.** We promise not to store content, and the MCP server keeps nothing
  between requests. Either the values are kept encrypted for a short time, which changes that promise, or
  the placeholder carries the value encrypted, which makes answers longer.
- **It only works inside our calls.** The person sees `[email 1]` in the chat, and tools connected directly
  to their AI app don't know what it means.
- **Sometimes the personal data is the point.** An email finder is useless if it hides the email. It needs a
  setting for each tool, and must be off where it would break the tool.
- **Detection misses things,** above all names, and differs by language. Never promise "no personal data
  reaches the model".
- **It doesn't take the data out of GDPR.** Data that can be turned back into a person's is still personal
  data. Ask a lawyer before making any claim about compliance.
- **Put-back is a way out for data.** A tricked agent could send `[email 1]` to an attacker's address. Only put
  values back where the workspace allows it.

## Smallest version
Emails, phone numbers, IBANs and card numbers only, because fixed rules find most of them without a model.
Off by default, one switch per workspace, and no putting back: the agent sees that something was hidden.

## Find out first
- Would European companies pay for this, or do they already get it from their AI vendor?
- Which data matters most to them, and in which languages?
- How often does it break a real task?

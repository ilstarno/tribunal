# Client matrix

Tribunal exposes a versioned local command contract. A client needs shell access for ordinary commands and paired standard I/O for the interactive consultation. It does not need a Tribunal plugin or account. Vendor names identify compatible invocation surfaces; no endorsement or bundled integration is implied.

| Priority | Client | Official product or visual reference | Live fixture |
| --- | --- | --- | --- |
| 1 | Claude Code | [Product and mark](https://claude.com/product/claude-code) | Not run |
| 2 | Codex | [Codex product](https://openai.com/codex/) · [Brand guidelines](https://openai.com/brand/) | Not run |
| 3 | Google Antigravity | [Official press assets](https://antigravity.google/press/) | Not run |
| 4 | Grok Build | [Grok Build product and mark](https://x.ai/build) | Not run |

Use Antigravity's own terminal integration. Tribunal does not reuse provider tokens, run a provider runtime as a proxy, or borrow any provider's branding for its own mark. Official marks are referenced at their source rather than loaded into the site on page view.

The CLI test uses an independent subprocess fixture. For each live client, verify that it can run `tribunal capabilities`, review the same synthetic checkout, and return a proposal that stays pending human review. Then run the corrected fixture and verify that the original findings disappear. Other clients use the same acceptance test.

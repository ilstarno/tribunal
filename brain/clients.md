# Client matrix

Tribunal provides one local command interface for findings and review proposals. The product names below identify the first workflows in the client guide.

| Client | Official reference | Start here |
| --- | --- | --- |
| Claude Code | [Product and mark](https://claude.com/product/claude-code) | Run `tribunal capabilities` in the terminal. |
| Codex | [Product](https://openai.com/codex/) · [Brand guidelines](https://openai.com/brand/) | Run `tribunal capabilities` in the terminal. |
| Google Antigravity | [Press assets](https://antigravity.google/press/) | Run the command from Antigravity's own terminal. |
| Grok Build | [Product and mark](https://x.ai/build) | Run `tribunal capabilities` in the terminal. |

Run `tribunal setup --install-agents CHECKOUT` only when you want to create an `AGENTS.md` guide. Append `claude` to create `CLAUDE.md` instead. Setup never overwrites an existing file.

The same terminal interface is available to other coding tools and CI runners. These workflows do not install a native integration or call vendor APIs. For two-way reviews, see the [consultation protocol](consultation.md). Its fixture uses a local test driver, not a vendor client.

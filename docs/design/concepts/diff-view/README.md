# The diff view: Quiet prototypes (issue #401, step 1)

**Status: a proposal awaiting the owner.** Context and recommendations: [`docs/design/diff-view.md`](../../diff-view.md); the decision: [ADR-0036](../../../adr/0036-diff-as-an-artifact.md) (Proposed).

Open `index.html` in a browser at 1440×900. Jump with `#panel`, `#review`, `#split`, `#comment`, `#proposal` and the theme with `?theme=dark` or `?theme=hc` (for example `index.html#split?theme=dark`); `t` cycles the theme, `v` toggles unified/split, `Esc` goes to the panel. System fonts, no build, no dependencies. Content is made up (acme/web-app, Anna, Bob). Regenerate the screenshots with `make concept-shots`.

| Screen | Light | Dark | High contrast | What it shows |
|---|---|---|---|---|
| Panel | ![](panel-light.png) | ![](panel-dark.png) | ![](panel-hc.png) | The diff beside the thread. The agent's message carries the `diff@1` card (a summary: files, counts, the base); "Open diff" opens the panel. Unified only, one chip per file, "Full width ↗" one tap away. Bob's question quotes the line it is about. |
| Review, unified | ![](review-light.png) | ![](review-dark.png) | ![](review-hc.png) | The full-width review: file tree with status and counts, **generated and lock files under "Collapsed"** (and as one-line notes in the list, "Show anyway"), version ("v2 of 2", "Compare with v1"), the key hints. |
| Review, split | ![](split-light.png) | ![](split-dark.png) | | The same view with the split toggle on (`v`), remembered per browser. |
| Anchored comment | ![](comment-light.png) | ![](comment-dark.png) | ![](comment-hc.png) | Bob's comment inline under `retry.ts:9`, the anchor in the header, and the agent's answer with the same anchor. "Ask my agent about this" is the one command that also serves search results. |
| Proposal | ![](proposal-light.png) | ![](proposal-dark.png) | | A diff that is not applied: the banner, a one-line **suggestion** with "Apply…" (a work turn after the owner's approval), "Dismiss". |

Without colour (high contrast): `+` and `−` in a gutter column, a solid left bar for added and a dashed one for removed lines, the `agent` badge and hexagon, text on every pill.

These are prototypes: hand-written CSS in the Quiet direction's tokens, none of it production code. The screens stand for a thread with a side panel; the sidebar is left out so the two parts under discussion get the width.

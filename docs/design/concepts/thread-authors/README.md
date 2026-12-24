# Thread authors: telling people and agents apart at a glance (#398, part 1)

> **Update (owner, Dec 11, #657):** the indent half of variant D was dropped: indentation means hierarchy, and an agent's
> message belongs to nothing above it. The tint for people, the quieter author line and compact metadata stay.

**Decided: variant D** (owner, Dec 8; built in #398, see [03](../../03-thread-ui.md) §2 and [04](../../04-design-language.md) §9). A **study and four prototypes**; the other variants are kept as the record.

Open `index.html`. Pick the variant with `?v=a|b|c|d` (or the keys `a` `b` `c` `d`) and the theme with `&theme=light|dark|hc` (key `t` cycles). It is self-contained: no build step, no fonts, no CDN. Colours are the real values from `apps/web/src/app/tokens.generated.css`, plus the **proposed** `surface-agent` and `surface-person` below. Every page shows the same two threads on the real layout (full width, reactions below the message, #407): a long **swarm thread** (lead, three sub-agents, one short message from Anna in between, a hub notice) and a short **person-to-person thread** with a named agent ("Ziggy · Agent · on behalf of Anna"). All names are fake.

## The problem

Today the distinction rests on the avatar shape (hexagon vs round), the `Agent` badge, the "on behalf of" line and a thin unit-colour rule ([03 §2](../../03-thread-ui.md), [04 §9](../../04-design-language.md)). That is correct and accessible, but in a swarm thread of twenty blocks it is **small**: you have to read headers to find the one message from a person. We want the person's words to stand out and the agents' output to recede, **without** the distinction depending on colour alone (04 §9).

## Study

| Source | What it does | What we take |
|---|---|---|
| **Linear, Agent Interaction Guidelines** ([linear.app/developers/aig](https://linear.app/developers/aig)) | Six principles. The first: an agent should always disclose that it is an agent, so a human has "instant certainty about who they are interacting with" and it "can never be mistaken for a person". Others: it works through the platform's native patterns, gives instant feedback, is transparent about its state, disengages when asked, and **cannot be held accountable** (a human keeps responsibility, with a clear delegation model). It prescribes a principle, not a visual treatment. | Already our base (ADR-0005, ADR-0027). Keep shape + badge + words as the carrier, and "on behalf of" as the delegation line. Any tint is **additional** to disclosure, never a replacement. |
| **Slack, the APP badge and "as the app" vs "as you"** ([docs.slack.dev](https://docs.slack.dev), app and messaging docs) | A message from an app shows an **APP** tag next to its name, so a bot never reads as a person. An app normally posts *as the app*; with user-token scopes it can post *as the user*, and that message is attributed to the user. Same row layout for both, so the badge does all the work. | A text badge is the cheapest reliable marker and survives every theme: we keep `Agent`. The "as you" case is exactly what ADR-0027 **forbids** (agents never act as their owner), so our equivalent is the explicit "on behalf of Anna" line, shown for every agent block. Slack does not tint by author kind: the row stays uniform. |
| **Assistant UIs** (ChatGPT, Claude.ai and similar chat products) | The assistant's turn is **unboxed**: text on the page, no bubble. The person's turn is **tinted** (a soft bubble or block, often right-aligned). Result: the eye finds the person's turns first, and the long machine output reads as the page itself. | The strongest precedent for **B / D**: tint the person, not the agent. It scales because agent output is long and frequent, people's messages short and rare. We keep left alignment and full width (no bubbles; 03 §1). |
| **Agent dashboards and run views** (agent consoles, CI-like run timelines, swarm UIs) | Many tools show a long machine log with the **human's prompt or intervention highlighted** (a coloured card or marker), and tool/sub-agent output **indented or collapsed** under its parent step. | Highlight the human interjection ("Skip e2e for now") and **indent agent output** so the swarm reads as one stream under the person who started it (**C / D**). Their heavy cards and per-step chrome we skip. |

Descriptions are from the public docs and product behaviour as we know it; no assets are copied. Slack and the assistant UIs are summarised from their general behaviour, so re-check details before quoting them in an ADR.

**What the study says:** the disclosure is settled (shape, badge, words). The open question is *emphasis*, and the precedent that scales is **people tinted, agents unboxed and a little quieter**. Tinting agents (A) is the opposite: in a swarm thread most blocks would be tinted, so the tint stops meaning anything.

## Variants

| | Idea | Screenshots |
|---|---|---|
| **A, agents tinted** | Agent blocks on a subtle sunken surface (`surface-agent`). People stay on the page. | [light](a-light.png) · [dark](a-dark.png) · [high contrast](a-hc.png) |
| **B, people tinted** | People's messages on a subtle accent-tinted surface (`surface-person`). Agents stay on the page. | [light](b-light.png) · [dark](b-dark.png) · [high contrast](b-hc.png) |
| **C, agents quieter** | Agents indented 34px, 12.5px text, 18px hexagon, medium-weight muted author line, compact metadata. No tint, no new token. | [light](c-light.png) · [dark](c-dark.png) · [high contrast](c-hc.png) |
| **D, combination** | B for people, plus a lighter C for agents (22px indent, 20px hexagon, medium-weight name, compact metadata, hub notices indented). One tint only. | [light](d-light.png) · [dark](d-dark.png) · [high contrast](d-hc.png) |

### A: agents tinted
![A light](a-light.png)
![A dark](a-dark.png)
![A high contrast](a-hc.png)

### B: people tinted
![B light](b-light.png)
![B dark](b-dark.png)
![B high contrast](b-hc.png)

### C: agents quieter
![C light](c-light.png)
![C dark](c-dark.png)
![C high contrast](c-hc.png)

### D: combination
![D light](d-light.png)
![D dark](d-dark.png)
![D high contrast](d-hc.png)

## Proposed tokens

Only A, B and D need them (C needs none). **`tokens.json` is not changed.** Values are OKLCH, like the generator's output, and the ratios are computed with the repo's own `contrastRatio` (`apps/web/src/shared/design/oklch.ts`) on the sRGB colours the browser draws. AA for text is 4.5:1.

| Theme | `surface` (today) | `surface-agent` (A) | `surface-person` (B, D) |
|---|---|---|---|
| Light | `oklch(1 0 262)` | `oklch(0.968 0.006 262)` (= canvas) | `oklch(0.962 0.017 273)` |
| Dark | `oklch(0.21 0.006 262)` | `oklch(0.185 0.006 262)` | `oklch(0.255 0.03 273)` |
| High contrast | `oklch(0.06 0.006 262)` | `oklch(0 0 262)` (= sunken) | `oklch(0.165 0.05 273)` |

Contrast of text on each surface (ink = `--color-ink`, muted = `--color-ink-muted`, accent = `--color-accent` for mentions and links):

| Theme | Surface | Ink | Muted | Accent | Surface vs `surface` |
|---|---|---|---|---|---|
| Light | `surface` | 14.26 | 5.46 | 5.05 | n/a |
| Light | `surface-agent` | 13.00 | 4.98 | 4.60 | 1.10 |
| Light | `surface-person` | 12.75 | 4.89 | 4.52 | 1.12 |
| Dark | `surface` | 15.45 | 5.94 | 6.97 | n/a |
| Dark | `surface-agent` | 16.25 | 6.25 | 7.33 | 1.05 |
| Dark | `surface-person` | 13.79 | 5.30 | 6.22 | 1.12 |
| High contrast | `surface` | 16.61 | 7.97 | 8.23 | n/a |
| High contrast | `surface-agent` | 16.68 | 8.01 | 8.26 | 1.00 |
| High contrast | `surface-person` | 15.37 | 7.38 | 7.62 | 1.08 |

**All pass AA (4.5:1) for body and muted text**, in the three themes; the lowest is the accent on `surface-person` in light, 4.52, which is tight (so mentions and links on a tint should stay `accent-strong`, or the tint should not get lighter in chroma). Two things to know:

- A tint is intentionally **subtle**: 1.05 to 1.12 against the page, far below the 3:1 a UI boundary needs. That is fine because the tint is only emphasis; shape, badge and words carry the meaning (04 §9). In **high contrast** a tint barely shows on near-black, so the prototype gives tinted blocks a 1px `line` outline there. That outline would be part of the build.
- The unit-colour rule and hexagon keep their existing 3:1 check; the checks in `theme-generator.test.ts` would add the two new surfaces (ink and muted ≥ 4.5 on both).

## Recommendation: **D**

- It follows the precedent that scales (assistant UIs): the person is the one tint, and the swarm's long, frequent agent output sits unboxed. In the swarm thread Anna's "Skip e2e for now" is findable at a glance; with A the swarm thread is five tinted agent blocks around it, so the page reads as a stack of boxes and the person's message is the odd one out only by absence.
- Indenting agents (from C) groups a swarm under the person who started it and gives a visible rhythm without a second surface. D keeps the indent small (22px) and the text full size, so agent output, the bulk of the content, stays easy to read. C's 12.5px text and 34px indent cost reading room on the narrow screens ([04 §10a](../../04-design-language.md)).
- Disclosure is untouched: hexagon, `Agent` badge, "on behalf of Anna", unit colour. Tint and indent only add.
- It needs only **one** new token (`surface-person`), not two.
- Weak spot: in a person-to-person thread with a named agent (Ziggy), the person tint makes the agent the "plain" one. That is the desired reading ("the humans are talking, the agent contributes"), but the owner should look at the second thread in each screenshot.

If the owner prefers zero new tokens and the least change, **C** is the fallback. **A** is not recommended.

## What D costs to build

- **Tokens:** `surface-person` in `tokens.json` for the light, dark and high-contrast themes, regenerated with `make gen-tokens`; add ink and muted ≥ 4.5 on it to the generator tests.
- **Views:** `features/messages` `AuthorView` / message block: a `data-kind` (person, me, agent, hub) from `author.mapper.ts` (which already decides the kind), with the tint on person and me, and the indent, hexagon size (20px) and header weight on agent and hub. The high-contrast outline goes in the same style.
- **Other places that show authored blocks:** the inbox preview and the narrow-screen thread (indent 22px should become 12px there) need a check; the composer, the panel and the directory are unchanged.
- **Tests:** a Playwright screenshot check per theme (the existing unit-colour check stays) and a Vitest case that the mapper exposes the kind. No API or domain change; no migration.
- **Size:** one small slice, about a day: one token, one component's styles, tests.

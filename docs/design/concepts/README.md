# Concept prototypes: three directions (issue #212)

Per [ADR-0033](../../adr/0033-design-system-foundations.md) part 5: three Linear-like but distinct visual directions as static HTML prototypes of the main screens. **The owner picks one**; the rest of D1 follows it.

Each direction is one self-contained `index.html` (no build step, no fonts, no CDN, no dependencies; system fonts only) and 10 screenshots at 1440×900 (`<screen>-<theme>.png`). Screens: **home** (work in progress), **thread** (code, cards, agents, handoff), **inbox** (with a wake-ask approval card), **profile** (an agent), **command** (command centre open over home), each in light and dark. Open `index.html#thread?theme=dark`; `t` toggles the theme, `⌘K` opens the command centre, `Esc` goes home. Content comes from the glossary's world: Anna, Bob and Carla, their personal agents, a service agent, and a swarm with two sub-agents. All names and values are made up.

| | [A · Quiet](quiet/README.md) | [B · Paper](paper/README.md) | [C · Console](console/README.md) |
|---|---|---|---|
| Feel | Linear itself: calm, neutral | A document: warm, roomy | A terminal: dense, technical |
| Base text | 13px sans | 14.5px sans, 15px serif prose | 12.5px sans, mono for status |
| Navigation | 232px sidebar | 264px sidebar, card canvas | 44px icon rail + thread list column |
| Thread side panel | Always on (details, session, log) | None; opens on demand | Narrow, always on (details, log) |
| Agent mark | Hexagon, `AGENT` badge, owner colour | Hexagon, pill badge, tinted band behind the message | Hexagon, mono `⬡ agent` tag, dashed rule |
| Without colour | Shape + badge | Shape + badge + band | Shape + tag + dashed vs solid rule |
| Accent | Indigo | Green | Blue |
| Corners | 6px | 10px (cards 16px) | 3px |
| Density (rows on home) | Medium | Low | High |
| Best at | The safe default; many screens, little noise | Long prose, code and tables; occasional users | Watching many agents; keyboard power users |
| Risk | Looks like Linear; agent mark is the only distinction | Wastes space in lists and inbox | Intimidating; small targets (needs the keyboard) |

**Shared across all three** (taken from ADR-0033 and `03-thread-ui.md`, not up for choice): blocks not bubbles, 75ch reading width with code and cards breaking out, hexagon for agents and round for people, the unit colour carried by a rule and the avatar, agents always say "on behalf of", light and dark from one token set, and every action reachable from the command centre with its keybinding shown.

These are prototypes: the CSS is hand-written per direction, not the token generator of ADR-0033, and none of it is production code.

**Narrow screens** (issue #292, step 1): [`narrow/`](narrow/README.md) takes the chosen Quiet direction to a 390×844 phone layout (drawer, sheet, full-screen command centre). A proposal awaiting the owner, not part of the three-way choice above.

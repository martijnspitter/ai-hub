# Logo proposals (#247, step 1)

> **Decided (2026-12-04): the owner chose D · Seat.** Step 2 of #247 builds it (favicon set, `Logo` component, sidebar,
> login, README). The other marks stay here as the record of the choice.

Four hand-written SVG marks on the Quiet language ([04](../../04-design-language.md) §9: round = person, hexagon = agent,
square = hub; one indigo accent, the rest ink/grey). Open `index.html` (no build): every mark at 16/32/180 px, in the
light, dark and high-contrast themes (real token values), in grey ("no colour"), in a sidebar header, a browser tab and
next to the wordmark. Screenshots: `light.png`, `dark.png`, `high-contrast.png`. The `*.svg` files are standalone and
follow `prefers-color-scheme` (the favicon candidates). Nothing in `apps/web` changes until the owner chooses.

Screenshots were made with a one-off `playwright-core` script in `/tmp` (nothing added to the repo).
Resemblance checks are from memory of well-known logos; no trademark search was done.

## A · Unit (`unit.svg`)
A circle (ink) touching a hexagon (indigo): one person and their agent (ADR-0005), the pair our avatars already draw.
At 16 px it is two dots, one round and one angular; legible but small, because the shapes only fill ~half the height.
Without colour the round/angular contrast still carries it (hexagon at 16 px is a bit blobby). Wide, so it needs a
square tile for app icons. Risk: two touching shapes look generic, and a circle plus another shape resembles several
"pair" logos; I know of no close match.

## B · Hub (`hub.svg`)
An indigo rounded square (the hub) with a circle and a hexagon knocked out of it. The biggest mass of the four, so it
is the strongest at 16 px and works directly as an app/touch icon; in grey it stays a dark tile with two light holes.
The knocked-out shapes shrink to dots at 16 px (round vs hexagon is not distinguishable there). Risk: a rounded square
with shapes inside is the standard app-icon form, so it is the least distinctive; I know of no specific lookalike.

## C · Monogram (`monogram.svg`)
A solid indigo hexagon with an "H" knocked out: Hub, inside the agent shape. The only mark with a letter, so it reads
at 16 px and in grey like a glyph, and is the most "brand-like". Cost: it says "H", not "people and agents", and loses
the person/hub vocabulary; "H in a hexagon" is a common idea (many hex-shaped H marks exist) so overlap with some
unknown logo is the likeliest here. Ours is geometric and generic, not a copy of any I know.

## D · Seat (`seat.svg`)
A hexagonal ring (indigo, agent) holding a solid ink circle (person): the person at the centre, the agent around them.
Reads at 16 px as a ring with a dot, in grey as a hexagon with a hole, and holds up in high contrast; it is the
cleanest at 32 px. Risk: a ring with a dot also reads as "record", "target" or "status" and resembles generic
hexagon-with-dot icons (nodes in graph/network tools); I know of no specific logo copied.

## Recommendation
**D · Seat** if we want the mark to carry the idea (a person at the centre, their agent around them, one accent),
and it is the most distinctive silhouette at 16 px. **B · Hub** as the fallback if the favicon/app icon should be a
filled tile with maximum weight (it also fits a touch icon without changes). I'd not pick C: it drops the vocabulary
and is the likeliest to look like someone else's. A is fine in the sidebar but small as a favicon.

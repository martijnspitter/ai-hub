# ADR-0036: Link previews (unfurls) by the standards, connectors for private content

- **Status:** Proposed (owner decides; nothing is built before the answers, #268)
- **Date:** 2026-12-06

## Context
A link in a message is a bare URL. The thread panel (#390) shows pull requests and issues with "state unknown", because the only
thing that supplies a state today is a `link@1` card that someone posted by hand (ADR-0026: the hub never fetches the URL).
Slack, Discord and Linear solve this with *unfurling*: a server-side robot reads oEmbed, Twitter Card, Open Graph or HTML metadata
and the client shows a card. A connector (Slack's "app unfurl") supplies richer and private previews.

**What a classic unfurl cannot do.** GitHub's Open Graph tags carry a title and description, **not** a pull request's state
(open, merged, draft). So the classic unfurl gives the panel a title and a site, but not the state the owner missed. State comes
only from a connector (the GitHub connector, M3, ADR-0009). The two halves are therefore separate deliverables with one shape:
a *preview* with an optional `state`.

Constraints: the server coordinates, it does not work (ADR-0006), but reading metadata is coordination; integrations are optional
adapters and run in async reactors (ADR-0009, ADR-0015); text passes the secret guard (ADR-0012); visibility is relevance, not
privacy (ADR-0007), yet a preview must never show a reader more than they may see; no company-specific code or hosts (ADR-0003).

## Decision (proposed)
Rules marked **fixed** follow the issue and are not up for choice. The numbered **choices** need the owner's answer; each is listed
below under *Open choices* with options and a recommendation. A rule that depends on a choice says so.

### Fixed
1. **Who fetches.** The **server**, in an async reactor after the message is stored (a policy on `message_posted` / `message_edited`
   that finds http(s) URLs), never the browser (CSP, privacy of the reader, rate limits). User agent
   `AI-Hub-LinkExpanding/<version> (+<hub url>)`. Result cached per URL with a short lifetime.
2. **Order.** connector → oEmbed → Twitter Card → Open Graph → HTML (`<title>`, `<meta name=description>`, favicon), first hit
   per field wins, like Slack. The preview records which source supplied it.
3. **Safety.**
   - SSRF: resolve the host, refuse private, loopback, link-local and cloud-metadata ranges, **re-check after every redirect**
     and pin the dialled IP so DNS can't change between check and connect. Only `http` and `https`, default ports unless the
     org allows others.
   - Limits (values: choice 5): bytes read (stop at `</head>` or the cap), total time, redirects, one fetch per URL per cache lifetime, a per-org rate limit.
   - Only **text** fields are kept (title, description, site name, favicon URL), length-capped, HTML-stripped, and passed through the
     **secret guard**. A match drops that field; it never fails the message.
   - oEmbed `html` is **never rendered or stored**: no iframes, no players. Only title, author and thumbnail URL are read.
4. **Visibility.** A classic preview reads only what an anonymous visitor sees, so it may be shown to everyone who sees the
   message. A connector preview is shown only to those the connector's connection covers: members of the org for an org
   connection, that person alone for a personal one. The server decides per reader, and a reader without access sees the plain link.
5. **Redaction.** A preview is data of its message: redacting or deleting the message deletes its previews (#114).
6. **Events.** Previews arrive through the event stream (`link_preview_resolved`, `link_preview_removed`) and a read-model
   projection, so clients stay "server decides, clients predict" (ADR-0018). Spec first (ADR-0016). Unavailable (blocked, timeout,
   4xx) is a stored result too, so the card says "unavailable" instead of retrying forever.

### Open choices
Each has options and a recommendation; the lead asks them one at a time.

**1. HTML parsing: library or our own parser.** `golang.org/x/net/html` is **not** in `apps/hub/go.mod` (only `x/text`, indirect),
so any choice other than "own parser" is a new dependency.
- 1a. `golang.org/x/net/html` (the Go team's tokenizer; BSD; tiny, we write ~150 lines of meta extraction ourselves). 
- 1b. A purpose-built unfurl library (`metagrab`, `embisto`, `unfurlist`): more features (JSON-LD), but a young, small-maintainer dependency, and its SSRF guard would still need our own dialer.
- 1c. A hand-rolled scanner on stdlib only (no new dependency): fragile on real-world HTML (comments, CDATA, odd quoting).
- **Recommend 1a.** Our own extraction on the standard tokenizer, our own SSRF dialer; no unfurl library.

**2. Images.**
- 2a. None in v1: title, description, site name, favicon letter/icon drawn by us.
- 2b. The hub proxies and caches `og:image` (Mastodon's model): no reader IP leak, no CSP exception, but needs storage, size and type checks, re-encoding, and cache expiry (more attack surface; ADR-0020 puts files on server disk).
- 2c. Hot-link third-party images: rejected (leaks the reader's IP, needs a CSP exception). Listed only for completeness.
- **Recommend 2a.** Ship text-only; add 2b as a follow-up ADR if cards feel empty.

**3. UI shape.**
- 3a. A compact card under the message, at most 3, the rest stay plain links.
- 3b. A hover card on every link, nothing under the message.
- 3c. Both.
- Prototypes: `docs/design/concepts/link-previews/index.html` (all three side by side; `?theme=dark` or `t`).
- **Recommend 3a.** It is visible without a hover (works on touch and in the terminal-minded flow), and it is where the state a reader
  wants ("merged") must sit. 3b is a pleasant later add; hover cards need a fetch-free source anyway (the stored preview), so 3c is cheap to add later.

**4. Opt-out.**
- 4a. Only the poster (and an admin) can remove a preview from a message (action + command, `link_preview_removed`).
- 4b. 4a plus an org setting that turns classic unfurls off (connector previews stay).
- 4c. 4b plus an allow-list of domains (classic unfurl only for these).
- **Recommend 4b.** The poster's remove is required; an org switch is one boolean and answers "my hub must not call out". Allow-list is a later amendment, the same way ADR-0035 grew its list.

**5. Limits and cache numbers.**
- 5a. Read at most 256 KiB (or to `</head>`), 5 s total, 3 redirects; cache 24 h for a hit, 10 min for a failure; 20 fetches per minute per org.
- 5b. Tighter: 64 KiB, 3 s, 2 redirects, 6 h / 5 min.
- 5c. Configurable by env from day one.
- **Recommend 5a**, constants in code; env later if someone needs it.

**6. Default for classic unfurl in a new org.**
- 6a. On (public pages only), the org can switch it off (choice 4b).
- 6b. Off until an admin enables it (nothing leaves the hub by default).
- **Recommend 6a.** Slack and Linear do the same, the content fetched is public, and the owner wants the panel to be useful out of the box.
  Note: the hub's address appears in the user agent and the target sees the link was posted.

**7. Hand-posted `link@1` card versus a generated preview of the same URL.**
- 7a. The card is the author's statement and wins: no preview for a URL that has a `link@1` card on the same message.
- 7b. Show both.
- 7c. A connector preview overrides the card's `state`, because it is live; the card's title stays.
- **Recommend 7a for v1** (classic unfurl never has state to override); revisit with 7c when the GitHub connector lands.

**8. What counts as a link.**
- 8a. Every http(s) URL in a message's Markdown text, in order, first 3 get previews.
- 8b. Only bare URLs, not links with custom text (`[text](url)`), which the author already labelled.
- **Recommend 8b.** An authored label is already a description, and it keeps previews rare and meaningful.

## Consequences
- Standalone first (ADR-0002): with no connector and no outbound network, messages work; links stay links.
- The thread panel gets titles and sites for any public link at once, and PR/issue **state** once the GitHub connector exists; until then those stay "state unknown" unless an agent posts a `link@1` card.
- A new outbound HTTP client with a hardened dialer lives in the server platform; it is the single place for SSRF rules and is tested against a local fake site and a fake oEmbed endpoint (no real network), including a private IP and a redirect to one.
- Work after acceptance (step 2 of #268): spec (`link_preview` in the message read model and the two events), reactor with given/when/then tests, a `LinkPreview` workshop component (loading, unavailable, private, open / merged / closed / draft) in light, dark and high contrast, the remove action, and a test that a reader without access never sees a connector preview.
- Answers to choices 1 to 8 are written into this ADR, which is then marked Accepted.

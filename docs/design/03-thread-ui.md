# AI Hub: the thread as a place to work (web)

> **Design note.** Canonical decisions live in [`docs/adr/`](../adr/README.md); where this note and an ADR disagree,
> the ADR wins. This note records how the web app shows a thread and why (slice #162: #159 layout, #160 who wrote it,
> #161 code blocks).

A thread is where work happens: long text, code, tables, diagrams, cards, and people and agents working together. It
is not a chat window. Later an artifact, editor or whiteboard may open beside it.

## 1. Layout (#159)

**Three columns when a thread is open:** the app's navigation | a compact thread list (18rem) | the open thread, which
fills the rest.

- **No thread open:** the space (channel, direct conversation, your agent) shows its full timeline: every thread's
  first message, oldest first, newest above the composer.
- **A thread open** (`/channels/dev/threads/msg_…`; the route already holds the thread id): the timeline shrinks to the
  compact list (each thread's first line, its author, its replies and an unread marker, latest activity first) and the
  thread takes the rest of the width. At 1440px the thread is about 62% of the viewport.
- **Icons, not text (#546):** the rail's header has a "Hide threads" icon button (`PanelLeftClose`); while the rail is hidden
  the thread header starts with "Show threads" (`PanelLeftOpen`), both `thread.toggleList`. The panel toggle
  (`PanelRightClose`/`PanelRightOpen`, `thread.overview`) is the last control of the thread header at every width: from `xl`
  it hides and shows the panel beside the thread, remembered per browser (the `overview` entry of the UI preferences);
  below `xl` it opens and closes the sheet (`?panel=overview`). Tooltips carry the name and the key ("Hide threads · [").
- **Keys:** `[` hides or shows the list; `]` the Overview; `Esc` closes the thread and the full timeline comes back. Neither fires while
  you type in a field (the composer keeps `Esc` for its suggestions).
- **Below `lg` (1024px):** the open thread takes the whole screen (the app's navigation and the list step aside) with a
  back control to the timeline.
- **The Overview beside the thread:** the thread pane is one flex column of its own (header, messages, composer). The
  **Overview** ([GLOSSARY](../../GLOSSARY.md): where the thread stands, kept current by its agents) is one more column beside
  it, which says less (#652): a head on one aligned row (**Overview**, the status badge, the hide button), tags under it
  (`Agents: n · n working`: the agents that took part and the sub-agents at work of swarms led from the thread, how many are in a turn now; amber or red when an agent stalled or failed, a button opening their lines, the sub-agents under their lead; `Waiting on you: n`, only
  when something waits on you, jumping to it), the people as small avatars (`+n` past eight) and the goal, then only
  **Progress** (waiting asks and handoffs first, saying who and since when; pull requests and issues are not topics here) and **Links**; nothing in the thread assumes it is the last column. It never lives in a message: there is no status card in the flow (an old `status@1` card is one quiet line linking to it).

**Full width.** A message fills the thread column (with its padding): running text, code, tables, cards, diagrams and
charts alike (#398). The owner's decision supersedes the 75ch cap of #159: one edge reads calmer than a ragged one,
and the column is already bounded by the window and the thread list. Tables scroll sideways instead of squeezing.

**Reactions** (#359, #398) sit in one row below the message: a chip per emoji, and the add-reaction button at the end
of the row (as in Slack and GitHub). The button shows on hover and focus of the message, always when the message has
reactions, and always on touch screens (coarse pointer). `r` opens the picker at that button. The top-right corner is
for the message menu only.

**Messages are blocks, not bubbles.** A header line (author, provenance, time), then the body. Consecutive messages
from the same author within five minutes share one header. Spacing and hairline dividers separate messages; no box
around each one. Bubbles suit short back-and-forth; they waste width and break long text, code and tables.

**Composer.** Full width at the bottom of the thread; the textarea grows with its text up to about twelve lines, then
scrolls.

## 2. Who wrote it (#160)

At a glance, every message shows which of four authors wrote it. Agents always disclose that they are agents (Linear
AIG), with a shape reserved for agents and "on behalf of" attribution (Atlassian AMP, Slack; ADR-0005, ADR-0027).

| Author | Avatar | Label | Unit colour |
|---|---|---|---|
| Me | round, initials | "You" | mine |
| My agent | hexagon | "Your agent" + `Agent` badge · harness · repo · session | mine |
| Another person | round, initials | display name · @handle | theirs |
| Another person's agent | hexagon | "Anna's agent" + `Agent` badge · "on behalf of Anna" · harness | the owner's |
| Another person's named agent (#402) | hexagon | "Ziggy" + `Agent` badge · "on behalf of Anna" · harness | the owner's |
| A service agent (acts for nobody) | hexagon | its name + `Agent` badge | its own |
| The hub (system notices) | neutral square | its name, muted | none (neutral rule) |

- **Unit colour:** a fixed palette of eight design tokens (`--color-unit-1` … `-8`, per theme, generated), picked
  deterministically from the person's id (FNV-1a). An agent uses its owner's colour, so a person's and their agent's
  messages read as one unit. A thin left rule on each message block carries it; the avatar uses it too.
- **Emphasis (#398, variant D):** a person's message (mine included) sits on one faint tint, `surface-person`; an agent's
  message stays unboxed and is not indented (#657: indentation means hierarchy, used only where something belongs to the row above, e.g. the sidebar's levels) with a quieter, muted author line and compact metadata; the
  hub's notices keep their neutral look. In high contrast a tinted block gets a 1px `line` outline. The tint is emphasis only:
  hexagon, badge and words still carry the distinction, and the unit colour still groups a person with their agent.
- **A named agent (#402):** its owner may give it a name of its own ("Ziggy"; `custom_name` on the agent, `display_name` is
  what is shown). The handle stays `@anna/agent`. The name never stands alone: the `Agent` badge and "on behalf of
  Anna" are shown wherever the name is (author line, mention, directory, panel, inbox, CLI). In your own sidebar it is
  still "My agent", with the name as a subtitle. The server refuses a name that equals a person's name or handle or
  another agent's (409 `name_taken`), so a named agent can't pass for anyone.
- **Never colour alone:** shape, label and the `Agent` badge always carry the distinction; colour only adds to it.
  Agents never get a photo or initials. The palette keeps 4.5:1 for avatar initials and 3:1 for rules and hexagons
  against the page, in light and dark (checked by Playwright).
- **Where it lives:** `features/messages/services/author.mapper.ts` decides kind, voice, label, shape and colour; views only draw
  (`AuthorView`, the `Avatar` primitive, `data-unit` → `--unit` and `data-voice` (person, agent, hub) in `styles.css`).
- The terminal UI gets the same distinction later.

## 3. Code (#161)

**Why fenced code didn't show as code:** it never reached the hub. The daemon's prompt and the hub skill told agents to
answer with `hub reply <id> "…"`; in double quotes the shell runs backticks as commands, so a fence vanished and the
code inside ran in the woken session. Agents now pass Markdown on stdin with a quoted heredoc
(`hub reply <id> - <<'EOF'` … `EOF`), which keeps backticks, `$` and newlines as written (prompt, skill, CLI help).

**Code blocks** (`shared/ui/code-block.tsx`):

- **Highlighting with Shiki, lazily:** one shared highlighter (`shiki/core` with the JavaScript regex engine, no WASM)
  is created by the first code block in a language we highlight; each grammar loads on demand in its own chunk. We
  highlight a curated set of about 30 common languages (`shared/lib/code-languages.ts`, with aliases like `ts`, `sh`,
  `yml`); any other language shows as plain text with its label.
- **Theme from our tokens:** Shiki's css-variables theme reads `--color-code-*` (light, dark and high contrast, generated: `app/tokens.generated.css`), so
  the colours follow the colour scheme with no second highlighting pass.
- **No layout shift:** we render Shiki's tokens into the same line boxes the plain text uses, so the block keeps its
  size when the colours arrive.
- **Header:** the fence's language (or "text") and an always-visible copy button ("Copied" for two seconds).
- **Long blocks** fold after 24 lines ("Show N more lines"); lines never wrap, the block scrolls sideways; the
  monospace font is the `--font-mono` token.
- **Diffs** (```` ```diff ````) colour their added and removed lines.
- **Inline code:** a subtle background, monospace, 0.9em.
- ```` ```mermaid ```` and ```` ```vega-lite ```` fences still draw diagrams and charts (ADR-0026); the code block is
  their fallback.

## 4. Closing and archiving (#287, #545)

A thread is **open**, **closed** or **archived** (glossary). The server decides; the web draws what it is told.

```
open ──close (person or agent, or the quiet rule)──▶ closed ──48 h, or archive now──▶ archived
  ▲                                                     │                                  │
  └───────────────── a new message, or reopen ──────────┴──────────────────────────────────┘
open ──archive──▶ (closed, then) archived        closed ──archive──▶ archived        archived ──archive──▶ unchanged
```

- **Two actions, Close and Archive.** `archive_thread` works from any state (an open thread gets `thread.closed` first, then
  `thread.archived` with reason `manual`; the timer's archives say `timer`). Same rights as `close_thread`: anyone who can
  see the thread, an agent only in a turn its owner started (`x-session-scope: agent`, ADR-0034).
- **Closing settles your inbox, in the same write.** The closer's open `mention`, `dm`, `reply` and `follow` items for the
  thread become `done` (the existing event); a person's call settles their personal agent's items too, so it isn't woken on
  a finished thread (a running turn isn't stopped: that stays the session's stop); an agent's call settles only its own,
  never its owner's (ADR-0027). **Other people's inboxes are untouched**: their items stay and the thread shows "Closed".
  The hub's own closes (the quiet rule) settle nothing. Repeating a close changes nothing.
- **An open ask for you** is never settled silently. `close_thread` and `archive_thread` take `open_asks`: `keep` (the
  default, as before: the ask and its item stay), `refuse` (nothing is closed: 409 `thread_has_open_asks`, with one entry in
  `errors` per ask, `field` its id and `detail` its question), `cancel` (close anyway: an ask for you alone becomes `cancelled` with
  `cancel_reason` `thread_closed`, its inbox item is dismissed, and the asker sees it "closed without an answer"; an
  ask that is also for someone else stays open for them, and only your own item for it is dismissed). The web
  (the `thread-lifecycle` feature: Close and Archive in the thread header, `x` / `shift+E`, `⌘K`, and on the thread selected in a channel's list)
  sends `refuse` first and, on that problem, asks "1 question for you is still open: answer it, or close anyway" (inside
  `⌘K` when it started there), then repeats the call with `cancel`; `hub close` and `hub archive` do the same with
  `--cancel-asks`.

## Sources

- Linear, *Agent Interaction Guidelines (AIG)*: <https://linear.app/developers/aig>. "An agent should always disclose
  that it's an agent"; an agent inhabits the platform natively.
- Atlassian, *AMP (Agentic Multiplayer Protocol)*: <https://atlassian.design/amp>. Identity and shared presence: every
  agent has a hexagonal avatar, a shape reserved for agents beside round human avatars; agents never impersonate
  people; agents acting on behalf of people say so.
- Slack, *Agent design*: <https://docs.slack.dev/concepts/agent-design>. Label actions "on behalf of [user]", so people
  see that a human authorized it and an agent did it.
- Baymard Institute, *Readability: the optimal line length*: <https://baymard.com/blog/line-length-readability>
  (50-75 characters per line).
- Chrome team, web.dev *Learn Design: Typography*: <https://web.dev/learn/design/typography> (45-75 characters;
  cap the measure with `ch` units).
- Shiki: <https://shiki.style/guide/bundles> (fine-grained bundles: `shiki/core` and one grammar per language on
  demand), <https://shiki.style/guide/best-performance> (one shared highlighter, load languages lazily) and
  <https://shiki.style/guide/regex-engines> (the JavaScript regex engine instead of the Oniguruma WASM).
- Code block patterns from chatcn (<https://chatcn.dev>) and shadcn (<https://ui.shadcn.com/docs/components/code-block>,
  <https://www.shadcn.io/ai/code-block>): a header with the language, an always-visible copy button, horizontal
  scroll instead of wrapping.

# ADR-0040: One Markdown editor: rich text on a remark engine, Markdown in and out

- **Status:** Accepted (the owner approved it Dec 20 2026, ask_01mabz7qt5eagbecb50zrbffvs; the variant was the owner's pick Dec 19 2026, ask_01ma6vqxb4fcmaswyaagyqfxp5, "C · Rich text, Markdown in and out"; #820)
- **Date:** 2026-12-20
- **Design ids:** `art_01ma6vqmv0fn7t9m1ftktgzc2g` (C, chosen); A `art_01ma6vqmkjemtr4x9asbfh5rg8` and B `art_01ma6vqmq8es1as6jxf9axw8x1` (not chosen, B is the fallback)
- **Relates to:** ADR-0001, ADR-0012, ADR-0016, ADR-0018, ADR-0019, ADR-0026, ADR-0033

## Context
The thread input is a plain `<textarea>`. Messages are Markdown everywhere else in the hub: agents write them with heredocs and
`shared/ui/markdown.tsx` renders them (remark with GFM, then rehype-sanitize, mentions and references added after sanitizing,
`mermaid` and `vega-lite` fences drawn as diagrams, ADR-0026). The input is the one place that does not speak Markdown: a
person writing a plan, a review comment or a reply with code types syntax by hand and sees the result only after sending.
The owner asked for "a full markdown editor" (#820) and picked, from three specimens, **C**: a rich-text editor whose
document is Markdown at both ends. A **ProseMirror**-sized editor is a dependency of the size ADR-0001 asks to record.

What must not break, because the rest of the hub depends on it:

- **The body is Markdown, the API is unchanged** (`post_message`, `reply_to_thread`; ADR-0016). The server, the CLI (`hub read`),
  agents and search only ever see the Markdown string. Nothing about rich text leaves the browser.
- **The secret guard reads that string** (ADR-0012). `rules.go` matches shapes such as `\bhubt_[A-Za-z0-9_-]{43}\b` and
  `ghp_…`. A serializer that writes `hubt\_abc…` hides a token from the guard, and shows backslashes in `hub read` and in
  every agent's context. This is the failure the round 19 spike found in Tiptap's default (it escapes every `_`).
- **The renderer and the editor must agree on what a text means.** If the editor shows a list and the renderer shows a
  paragraph, the person is lied to on send.
- **Everything the composer does today keeps working**: `↵` sends, `@` suggests people and agents, `/` at the start offers
  commands (#668), drafts per thread, Send and Send later (#787), grows to about twelve lines, `Esc` closes suggestions, a labelled
  textbox with combobox semantics. And **phones** (design language: docked above the keyboard, 16px text, 44px targets) must
  work, which is the one thing nobody could check at a desk: contenteditable on iOS and Android is where rich-text editors fail.

## What we measured (Dec 20 2026)
Registry data from `npm view`, bundle sizes from a throwaway esbuild bundle (`--minify`, gzip -9) of a minimal editor per
option (editor, history, GFM, parse and serialize; no UI), and a headless run (jsdom) of Milkdown 7.26.1 on the serializer
cases below. All MIT. The throwaway is not committed; the build PR repeats the measurement with the real Vite chunk.

| | **Milkdown** (`@milkdown/kit`, 7.26.1) | **Tiptap + a remark bridge** (`@tiptap/core` + starter kit 3.35.3, our bridge) | **`prosemirror-markdown`** (1.14.3, our schema and bridge) |
|---|---|---|---|
| Size, gzip, whole chunk | **153 KB** (core, commonmark, GFM, history, listener, clipboard) | **164 KB** with remark (38 KB); tables, task list and strike extensions come on top (about +10 KB, estimate) | **114 KB** without GFM (markdown-it parser); with a remark bridge as the others, about 150 KB |
| Of which the renderer already ships | remark, GFM, unified (about 38 KB) | same | same if bridged; markdown-it is extra if not |
| Parser shared with the renderer | **Yes, by construction**: its transformer is `unified` + `remark-parse` 11 + `remark-gfm` 4 + `mdast-util-to-markdown`, the versions `react-markdown` 10 uses | **No** out of the box: `@tiptap/markdown` is `marked`-based (and `tiptap-markdown` markdown-it). Sharing it means writing the mdast↔ProseMirror bridge ourselves | **No**: markdown-it, no GFM. Sharing it means writing the same bridge |
| Round-trip fidelity | 26 of 33 probes byte-equal, 7 need our rules (see below); mermaid and vega-lite fences byte for byte (round 19: the 37-case corpus held) | Held in the round 19 spike with `_` escaped everywhere | Tables, task lists and strikethrough are not parsed (`~~gone~~` becomes `\~\~gone\~\~`) |
| Escape control | One hook: the `remark-stringify` options (`handlers`, `unsafe`), an API the engine documents | Ours in the bridge (we own the serializer) | Ours (`esc` and the serializer rules) |
| Mobile contenteditable | ProseMirror view underneath (same as the others); nothing of its own on top | Same ProseMirror view | Same ProseMirror view |
| Maintenance | **One npm maintainer** (`mirone`); 9 releases from Jun to Dec 2026 (7.21.2 → 7.26.1, last Dec 20); 20 `@milkdown/*` packages, one repo | A company (6 npm maintainers); 3.35.3 released Dec 18; core is MIT, paid parts are not ours | One maintainer, the author of ProseMirror; 1.14.3 released Dec 17 |
| Code we write and keep | The escape rules, the paste rule, the keymap, the UI | All of those **plus** the whole mdast↔ProseMirror bridge (about what Milkdown's transformer is) | Same as Tiptap |

The engine underneath all three is **ProseMirror** (`prosemirror-model`, `-view`, `-state`, `-transform`, `-commands`,
`-history`, `-inputrules`, `-keymap`, `-schema-list`, `-tables`, all 1.x, one maintainer of long standing); the choice is
about the layer on top. What the Milkdown run showed (33 probes in two runs, each `Markdown → document → Markdown`):

- **Held, byte for byte:** `hubt_abc123_def456`, `ghp_AbCd_efGh1234`, `snake_case_word`, `src/a_b/c_d.go:12`, task lists,
  `~~strike~~`, `@anna #812 ENG-1234`, inline code with `_`, quotes, headings, both bullet markers and both emphasis
  markers (the delimiter you wrote is kept), links with `_`, a `mermaid` fence and a `vega-lite` fence.
- **Needs our rules, the engine's defaults write visible backslashes or change the text:** `Q&A` → `Q\&A`; a lone `*`, `~` or `` ` ``
  in prose (`2 * 3`, `a*b }`) → escaped though nothing could pair with it; `[x] done` → `\[x] done`; a trailing `_` →
  `\_`; a bare URL `https://x.y/a_b_c?q=1&r=2` → `<https://x.y/a_b_c?q=1&r=2>`; a bare email → `<me@x.io>`; a table's
  `|---|---|` → `| - | - |` (harmless, but it shows in `hub read`); a hard break (two spaces and a newline) → `\` and a
  newline; raw HTML (`use <T> generics`, `<b>x</b>`) is kept as an HTML node, which our schema must not have (decision 2).
- **Intraword `_` is already left alone** by the version we measured (that is `mdast-util-to-markdown`'s own rule, and it is
  correct CommonMark: an underscore between two alphanumerics never makes emphasis). We do not rely on it: the rule is ours
  and a test pins it, so an upgrade cannot regress it.

## Decision

### 1. The engine is Milkdown (`@milkdown/kit` `^7.26.1`), headless, behind our own UI
- **One direct dependency, `@milkdown/kit`** (MIT), using its core, `preset-commonmark`, `preset-gfm`, history, listener and
  clipboard parts. **Not** `@milkdown/crepe`: it is a finished UI (Vue, CodeMirror, KaTeX, 5.4 MB unpacked) and would
  bring a second design system next to ADR-0033's; the toolbar, menus and popovers are ours, on Base UI and our tokens.
  **Not** `@milkdown/react`: the seam (decision 6) owns the lifecycle, and a 40-line hook does not need a package.
- Why Milkdown: it is the only one of the three where the editor **is** the remark pipeline (decision 2), so the work we would
  otherwise write (a bridge) exists and is maintained, and the part we must own (escapes, paste, keys) has a documented
  hook. Tiptap is the better-known product and has more hands on it, but it is `marked`-based for Markdown, so "one
  parser" would be our bridge on top of it, and its own Markdown path is the one that escaped every `_`.
  `prosemirror-markdown` is the leanest and the least finished (no GFM).
- **What would make us switch** (the corpus and the seam make it a contained change, not a rewrite):
  1. the real-device pass fails on a phone (decision 8): the engine is not the question then, rich text is; go to B or A;
  2. Milkdown has no release for six months, or a security advisory stays open for a month: move to Tiptap or to
     ProseMirror with **our** bridge. The schema, the escape rules, the paste rule, the keymap and the whole corpus are
     engine-independent (they test `Markdown → document → Markdown`), so what is lost is only the glue;
  3. we find ourselves patching Milkdown's transformer (more than about 100 lines of patches or a fork);
  4. the real chunk is over **200 KB gzip**, or the 12-line editor takes more than 150 ms to mount on a mid-range phone.

### 2. One parser: the editor and the renderer read Markdown with the same pipeline
- A single module, `shared/lib/markdown-pipeline.ts`, lists the remark plugins and options (`remark-parse`, `remark-gfm`, and
  anything we add later). **`shared/ui/markdown.tsx` and the editor both take their plugins from it**; nobody lists
  `remarkGfm` twice. The editor adds only what turns mdast into a ProseMirror document (Milkdown's transformer), and the
  renderer only what turns it into React (remark-rehype, sanitize, mentions, references).
- What `@milkdown/preset-commonmark` adds on its own is `micromark-extension-cjk-friendly` (emphasis next to CJK text). The
  renderer does not have it today. The build PR **resolves that one difference in the open**: either the shared pipeline
  gets the extension (the renderer improves for Japanese and Chinese text), or the editor turns it off. Not "both differ".
- **A parity test keeps them in step**: for every corpus case, the renderer's parse of the original and the renderer's
  parse of what the editor writes are the same mdast, positions stripped. If someone changes one pipeline, this test says so.
- Mentions (`@anna`, `@anna/agent`) and references (`#812`, `ENG-1234`, `acme/web-app#12`) stay **plain text** in the
  document and in the Markdown, as today. The renderer makes the chips and links (after sanitizing). The editor may
  draw a chip as a decoration while typing; it never invents a node the Markdown cannot say, so there is nothing to lose
  on the way out.
- Raw HTML is not in the editor's schema, as it is not in the renderer's (no raw HTML, ADR-0018): the build leaves the
  preset's `html` node out, so `<T>` typed in the editor is text, and the parity test has `use <T> generics` and `<b>x</b>`
  among its cases. Pasted HTML keeps only what the schema has (decision 4, rule 5).

### 3. The serializer escapes only where Markdown needs it (and never breaks a token)
The editor writes Markdown with `remark-stringify`, through **our** `text` and `link` handlers and a narrowed `unsafe`
list (the hook the engine documents). The rules, each a test in the corpus:

1. **Never a backslash inside a word.** `_` between two alphanumerics is never escaped (CommonMark: it cannot make
   emphasis there), and nothing is escaped inside a run of `[A-Za-z0-9_.:/@#-]`. Tokens, snake_case
   names, paths, `hubt_…` and `ghp_…` shapes, `ENG-1234` and `acme/web-app#812` come out as they went in. A property test
   writes text from an alphabet without Markdown specials (letters, digits, space, `_ . - / @ # :`) into the editor
   and asserts the Markdown is **equal to the text and contains no `\`**.
2. **Escape a character only if leaving it alone changes what the renderer shows.** A lone `*`, `_`, `~` or `` ` `` with no
   partner later in the same block is not escaped; `&` only where it would start a character reference (`&amp;`, `&#38;`);
   `<` only where it could start a tag or an autolink; `[` only where a link or reference could follow (`](`, `][`, `]:`);
   `#`, `>`, `-`, `+`, `*`, `1.` and `1)` only at the start of a block, where they would start one. When in doubt the
   engine's escape stays; the rule is "fewer, never wrong", and the parity test is the judge.
3. **Autolinks are written as typed.** A link whose text is its URL (or an email, or `www.…`, GFM's literal autolinks) is
   written bare, not as `<…>`; it falls back to `<…>` only when the bare form would not read back as the same link.
4. **Fences are kept verbatim.** A code block writes its language, its info string, and its content byte for byte, with a
   fence one backtick longer than the longest run inside (the engine's rule). `mermaid` and `vega-lite` fences are code
   blocks like any other, so a diagram's source is never reformatted, re-indented or re-escaped. Same for inline code.
5. **Stable.** Writing what we just wrote and reading it back gives the same text (`serialize ∘ load` is idempotent), so a
   draft that goes through the editor twice does not drift.
6. **Table delimiter rows** are written as `|---|---|` (the width the author typed or three dashes), not `| - | - |`.
   Alignment colons are kept.

The corpus (`corpus.fixtures.ts`, run in Vitest) is the **37 round 19 spike cases** plus the probes above. Per case it checks
**G1** `parse(serialize(load(S)))` equals `parse(S)` as mdast with the renderer's pipeline; **G2** idempotence; **G3** byte
equality for the verbatim set (fences, inline code, tokens, URLs, mentions, references, a log); **G4** the no-backslash
property. A **secret-shaped fixture** list (fake values of the shapes in `secretguard/rules.go`, never real credentials,
ADR-0012) goes through the editor in a Playwright test that sends and checks the request body is unchanged. The corpus
runs headless, which needs a DOM: either a DOM environment as a dev dependency (`jsdom`, justified in the PR) or the
Playwright runner against the workshop page; the build PR picks one, the cases are the same.

### 4. The paste rule: a log becomes a fenced code block
On paste, in this order (the handler is ours, not the engine's default):

1. **Inside a code block**: insert the text literally, nothing else applies.
2. **`⌘⇧V`** (paste as plain text): insert the text literally as text, nothing else applies.
3. **Log-looking `text/plain`** becomes a fenced code block (no language). *Log-looking* is `looksLikeLog(text)`, a pure
   function in `shared/lib` with a table test:
   - the text has **at least 4 non-empty lines**, and **at least 60 %** of them match one of: a leading timestamp (ISO
     `2026-12-20T10:21:03`, `2026-12-20 10:21`, `10:21:03`, syslog `Dec 20 10:21:03`, optionally in `[ ]`); a leading level
     (`INFO`, `WARN`, `WARNING`, `ERROR`, `FATAL`, `DEBUG`, `TRACE`, `PANIC`, bare or in `[ ]`, or `level=…`); a stack frame
     (`    at name (file:12:5)`, `  File "x.py", line 3`, `goroutine 12 [running]:`, `\tpkg/file.go:44 +0x…`,
     `Traceback (most recent call last):`); at least three `key=value` pairs (logfmt);
   - **and** the text has **no line that starts a fenced block** (it is Markdown with a fence already) and the clipboard
     has **no `text/html` with structure elements** (`p`, `h1`–`h6`, `ul`, `ol`, `li`, `table`, `blockquote`, `a`): copy from a rendered page is rich text, copy
     from a terminal or editor (`div`, `span`, `pre`, `br` only, or no HTML) is plain.
   One undo (`⌘Z`) turns it back into the pasted text; a short notice offers "Paste as text".
4. **Other `text/plain`** is parsed as Markdown with the shared pipeline and becomes formatting (the owner's pick).
5. **`text/html` with structure elements** is read through ProseMirror's DOM parser **against our schema**: whatever the
   schema has survives (paragraphs, headings, lists, quotes, code, tables, links, bold, italic, strike); styles,
   images, classes and everything else are dropped.

A pasted text longer than the message limit (10,000 characters, ADR-0016) is pasted whole and refused by the hub at send as
today; the editor does not cut it. *(Amended 2026-12-24, #885: the limit is 40,000 characters, and the composer says a text is
over it before you send; the editor still doesn't cut it.)*

### 5. The seam: `MarkdownEditor` in `shared/ui`, one lazy chunk, a textarea first
- `shared/ui/markdown-editor.tsx` is the one component. **Nothing outside it imports Milkdown or ProseMirror**; lint
  (`knip`, the web guardrails) and a boundary test enforce it. It is a primitive: it knows Markdown and a text caret, not
  threads, drafts or sending.
- **The Markdown string is the value.** Drafts, `AppendToDraftCommand`, Send later and the API all keep working on a
  string; the draft storage format does not change (an old draft is Markdown, a new draft is Markdown).
- **Two implementations behind one props type.** `TextareaMarkdownEditor` (today's textarea, plus the same
  `format` commands inserting Markdown around the selection) is rendered first, always. The rich editor is a dynamic
  import (`markdown-editor-rich.tsx`, a `*-renderer.ts`-style lazy chunk like Mermaid and Shiki), requested when the
  composer mounts and the browser is idle (on first focus when `Save-Data` is on). **The swap happens only while the
  textarea is empty or not focused**: a person who started typing before the chunk arrived is never moved mid-sentence;
  the swap waits for the send or the blur. If the chunk fails to load, the textarea stays and nothing breaks: that is also
  the fallback of the fallback.
- **The fallback B uses the same seam.** If the phone pass fails (decision 8), a CodeMirror 6 live-Markdown implementation
  (about 175 KB gzip in the same minimal measurement) replaces the rich one, and, per device (`pointer: coarse`), the
  textarea implementation can be what phones get while desktops keep the rich editor. No caller changes.

```ts
// shared/ui/markdown-editor.tsx (props; the rest is internal)
export interface MarkdownEditorProps {
	/** The Markdown. The editor replaces its document only when this differs from what it last reported. */
	readonly value: string;
	readonly onChange: (markdown: string) => void;
	/** `↵` (outside a code block) and `⌘↵` (everywhere). The caller sends. Never called during IME composition. */
	readonly onSubmit: () => void;
	/** The text before the caret in the current block, as plain text; what `@` and `/` suggestions read. */
	readonly onCaretText?: (before: { text: string; atStart: boolean }) => void;
	/** Called first on every key; return true to consume it (the open suggestions take ArrowUp, ArrowDown, Tab, `↵`, `Esc`). */
	readonly onKeyDownCapture?: (event: KeyboardEvent) => boolean;
	readonly label: string; // the accessible name, translated by the caller (ADR-0019)
	readonly placeholder?: string;
	readonly disabled?: boolean;
	readonly maxLines?: number; // grows to this many lines, then scrolls (12)
	readonly toolbar?: boolean; // the formatting toolbar; on a phone it sits above the keyboard
	/** ARIA the suggestions need: role, aria-expanded, aria-controls, aria-activedescendant, aria-autocomplete. */
	readonly aria?: Readonly<Record<`aria-${string}` | "role", string | boolean | undefined>>;
	readonly handle?: Ref<MarkdownEditorHandle>;
}

export interface MarkdownEditorHandle {
	focus(): void;
	/** Replace the last `length` characters before the caret with `text` (completing a mention). */
	replaceBeforeCaret(length: number, text: string): void;
	/** A formatting command: the same function a toolbar button, a shortcut and an action run. */
	format(kind: "bold" | "italic" | "code" | "strike" | "link" | "bulletList" | "orderedList" | "quote" | "codeBlock"): void;
}
```

### 6. Keys
In every implementation (ADR-0033: an action runs from the key, the toolbar and the command centre alike):

| Key | Does |
|---|---|
| `↵` | **Sends.** In a list item, a quote or a paragraph too. During IME composition it only confirms the composition |
| `⇧↵` | **Continues**: a new paragraph; in a list a new item (on an empty item it ends the list); in a quote a new paragraph in it; in a code block it **leaves** the block into a new paragraph |
| `↵` in an **open code block** | Inserts a line in the block; it does not send. `⌘↵` sends from anywhere (the existing `message.send` binding) |
| `⌘⇧K` | Link: a small popover for the address over the selection (a URL pasted over a selection makes the link directly). **`⌘K` stays the command centre** |
| `⌘B` `⌘I` `⌘E` `⌘⇧X` | Bold, italic, inline code, strikethrough. `ctrl` for `⌘` off macOS (`mod`) |
| `⌘⌥C` | Code block |
| `⌘Z` `⌘⇧Z` | The editor's own history while it has focus (the `mod+z` of a pending answer does not fire while typing) |
| `Esc` | Closes the suggestions first (as today), then nothing |

- Also as typed: `**x**`, `_x_`, `` `x` ``, `~~x~~`, `- ` and `* ` (bullet), `1. ` (numbered), `[ ] ` (task), `> ` (quote), `# ` to `### ` (heading), and ` ``` ` plus a language and `↵` (code block). Lists, quote and code block have toolbar buttons and
  shortcuts too, chosen in the composer PR against the actions inventory test so that none clashes with the app's keys or the browser's (digit
  chords like `⌘⇧8` are avoided: they are different keys on other layouts).
- Each formatting key is an **action** in the `composer` group (`composer.bold`, `composer.italic`, `composer.code`,
  `composer.strike`, `composer.link`, `composer.codeBlock`, …), `where: "composer"`, firing while the person types in the editor,
  so the command centre lists them and `?` shows them. An action names one command (`FormatDraftCommand({ scope, kind })`);
  its handler calls the **composer editor adapter**, the one layer that touches the mounted editor's `handle` (ADR-0018:
  views and use cases never reach into the DOM). With the textarea showing, the same command inserts the Markdown.
- Accessible: a labelled textbox with the combobox semantics the suggestions need (the `aria` prop; the build PR checks
  it with VoiceOver on macOS and iOS and TalkBack, and keeps `role="textbox"` with `aria-multiline` and a live region for
  the suggestions if combobox on a contenteditable does not read well); toolbar buttons are labelled, 44px on a phone;
  every shortcut has a button, and keys stay a shortcut, never the only way.

### 7. The editor is shown with the design language
The build PR adds the editor pattern to `04-design-language.md` (tokens only, the three themes, the phone layout: toolbar above the keyboard,
16px text, 44px targets, the composer docked above the keyboard with `visualViewport`) and a workshop specimen (light, dark, high contrast,
phone). No new colours or fonts; the same field styles as `Input` and `Textarea`.

### 8. A real-device pass gates the composer
**PR 1 merges behind no caller; PR 2 (the composer) does not merge until a real-device pass is posted in #820**, on an
iPhone (Safari) and an Android phone (Chrome), with the keyboard's predictions on: typing a long paragraph with autocorrect, a
Japanese or Chinese IME composition, swipe typing, `↵` and `⇧↵` (a soft keyboard has no `⇧↵`: the toolbar's "new paragraph" and
the send button cover it), selection handles and copy and paste, a list and a code block through the toolbar, `@` suggestions, the caret and
the toolbar above the keyboard after the keyboard opens and closes, and a thread that scrolls while the editor has focus.
**It fails** on any lost, duplicated or reordered text, a caret that jumps, a composition that commits twice, or a send that is
unreachable. On a fail: B behind the same seam, or A (the textarea with the toolbar) for phones only, as decision 5 says, and
a note under this ADR; the desktop work is not wasted either way.

### 9. Where it is used, and how it ships
The composer first (threads and direct conversations), then the other Markdown fields that use `Textarea` today:
New thread's first message, Send later's edit, the ask note, the handoff request. Plain fields (names, titles, one-line inputs)
stay `Input` and `Textarea`. Not in this decision: attachments and images (there are none), editing together (M4), editing a
posted message in the web.

```mermaid
flowchart LR
  C["Composer use case<br/>draft · suggestions · send"] -->|"value, onChange, onSubmit"| E["MarkdownEditor<br/>shared/ui"]
  E -->|"idle, dynamic import"| R["Rich editor chunk<br/>Milkdown on ProseMirror"]
  E -.->|"first, and the fallback"| T["Textarea implementation"]
  R -->|"document"| S["remark serializer<br/>our escape rules"]
  S -->|"Markdown string"| C
  C -->|"post_message / reply_to_thread"| H["hub-server<br/>secret guard reads the string"]
  P["markdown-pipeline.ts<br/>remark-parse · remark-gfm"] --> R
  P --> M["markdown.tsx<br/>the renderer"]
  H -.->|"later: the same string"| M
```

## Consequences
- **One new direct dependency**, `@milkdown/kit` (MIT, `^7.26.1`), and with it ProseMirror and its `prosemirror-*` packages
  and the remark and micromark packages that `react-markdown` already brings. The chunk is about 150 KB gzip (about 115 KB on top
  of what the renderer already ships), loaded lazily; the main bundle does not grow. The build PR states the real number and
  adds the dependency to its description as AGENTS.md asks (`make report-new-deps`). `jsdom` as a dev dependency for the corpus is
  decided and justified in PR 1 (or the corpus runs in Playwright).
- **One maintainer upstream** is the main risk of this choice, and it is why the escape rules, paste rule, keymap, schema
  and corpus live in our code and our tests, not in patches to the engine: the switch in decision 1 is a swap of the glue.
- **The secret guard is unchanged.** What it sees is what the person typed, because of rule 1 of decision 3 and a Playwright
  test that sends a secret-shaped fixture. **Optional hardening, not part of this decision:** also scan the body with
  Markdown backslash escapes removed (a small change in `secretguard`, ADR-0012); it would catch a token escaped by any
  other writer (a hand-typed `hubt\_…`). Say so if you want it.
- **The renderer gets a shared module and maybe an extension** (decision 2); `markdown.tsx` otherwise does not change.
- **The composer's model moves into the editor**: caret offsets in a string (what `onSelect` and `caretAfterRender` do today)
  become `onCaretText` and `replaceBeforeCaret`; `@` and `/` read the plain text before the caret, `/` only when the
  caret is in the first block at its start. That is composer-feature work in PR 2, behaviour-preserving, with its Playwright
  tests (`↵`, `⇧↵`, `@`, `/`, drafts, Send later) running unchanged on the new field.
- **Some normalisation is accepted and visible in `hub read`**: a hard break from a paste is written as a trailing `\`
  (it survives trimmed whitespace; a `⇧↵` is a paragraph, not a break), and what the corpus finds besides. Stable
  (decision 3, rule 5), never changes the meaning. The delimiter you typed (`*` or `_`, `-` or `*`) is kept.
- **A phone may not get rich text.** That is the point of the gate (decision 8) and of the seam.
- **Tests:** Vitest for the corpus (G1 to G4), `looksLikeLog`, the escape rules and the parity test; Playwright for the keys,
  drafts, suggestions, Send later, the secret-shaped send, three themes and a phone viewport; the real-device pass by hand, posted as a
  checklist in #820.

## The three build PRs that follow
1. **Editor in `shared/ui`** (`Refs #820`): `markdown-pipeline.ts` and `markdown.tsx` on it; `MarkdownEditor`, the textarea and rich
   implementations, the serializer rules, `looksLikeLog` and the paste handler, the toolbar, the corpus and parity tests, the specimen, the design-language
   section. No caller yet. Adds `@milkdown/kit`. After it: **the real-device pass** (decision 8).
2. **The composer** (`Refs #820`), after #846 moves it out of `features/chat` into `features/composer`: the composer view and use
   case on `MarkdownEditor` (`onCaretText`, `replaceBeforeCaret`, `onKeyDownCapture`), the `composer.*` format actions
   and command, the adapter, Playwright for send, `⇧↵`, `@`, `/`, drafts, Send later and the round trip in three themes and on a
   phone. Merges only with the pass posted.
3. **The other Markdown fields** (`Closes #820`): New thread, Send later's edit, the ask note, the handoff request.
   The dogfood of ADR-0022 (the owner writes a list, a code block and a link without typing syntax) closes it.

## Open points for the build, not for this decision
- The exact `unsafe` list of rule 2, found by the corpus and the property test rather than argued here.
- Whether the toolbar offers "new paragraph" on a phone as a button or as a long press on Send (decision 8 needs one of them).
- Table creation: tables are read, kept and written like any Markdown; a "table" button is not in the first slice.

## Build notes (PR 1, #820)
Not amendments: nothing decided above changed. These are the points this ADR left to the build, and what the build found.
- **The corpus runs headless, with no `jsdom`.** Milkdown 7.26.1 can run without a view (`Editor.make().enableView(false)`: the
  parser and the serializer only), so `corpus.test.ts` and `escapes.test.ts` run in Vitest's `node` environment on the same list of
  plugins the rich editor uses (`engineParts()`). Playwright runs the specimen for what needs a DOM (keys, paste, the swap).
- **The CJK difference does not exist in this version.** `micromark-extension-cjk-friendly` is no longer part of the `commonmark`
  preset: it is an opt-in plugin (`remarkCjkFriendlyPlugin`) that the editor does not add. Both sides read emphasis next to CJK text
  without it (a corpus case says so), `markdown.tsx` read the same before, and adding the extension for both is one line in
  `shared/lib/markdown-pipeline.ts` if the owner wants Japanese and Chinese emphasis to improve.
- **The editor's schema has no raw HTML (as decided) and no image node.** A pasted Markdown image stays text (its `!` and `[` escaped), so
  composing a message fetches nothing; images come with attachments. An HTML node in a source (`use <T> generics`) reads as the
  text it is, and the parity test compares those cases as text, since the renderer drops raw HTML.
- **Escapes:** one rule beyond the list in decision 3: `*`, `_`, `~` and a backtick are escaped only when CommonMark's flanking
  rules let them open or close *and* a partner can exist in the same block (`escapedDelimiters` in `serializer.ts`). Where a `_`
  follows punctuation and has a partner, it is emphasis and is written escaped: the property test of rule 1 is about words, tokens
  and paths, with a joiner between letters and digits.
- **Tables** are written with one space of padding and no column alignment (`tablePipeAlign: false`, an option of the shared
  `remark-gfm` entry, which only the writer reads), so an agent's table is not re-padded; the delimiter row is `| --- | --- |`,
  at least three dashes, alignment colons kept.
- **The link is asked for in a bar docked on the field**, not a popover at the caret: no positioning against a selection, and the
  same on a phone with the keyboard up. `⌘⇧K` opens it; a web or mail address only (`linkTarget`).
- **"New paragraph" is a toolbar button on a coarse pointer or a narrow screen** (the open point of decision 6): a soft keyboard has no `⇧↵`.
- **The props gained** `labels` (the toolbar's, the link bar's and the paste notice's words: shared never translates, ADR-0019),
  `implementation` (`"textarea"` keeps the textarea and never loads the rich chunk: the per-device seam of decision 5) and `className`.

## Build notes (PR 2, #820)
Not amendments: nothing decided above changed. The points decision 6 left to this PR, and what the build found.
- **The chords of the lists and the quote** (chosen against the actions inventory and the browsers' own): `⌘⌥L` (bulleted list), `⌘⌥O` (numbered list) and
  `⌘⌥Q` (quote), the family of `⌘⌥C`. Letters, since digit chords are other keys on other layouts. The presets' own keymaps for them and for the
  headings (`⌘⌥0` to `⌘⌥8`, `⌘⇧B`) are left out of the engine (`engine.ts`): PR 1 said they were removed, and they were not. The actions are
  `composer.bold`, `italic`, `code`, `strike`, `link`, `bulletList`, `orderedList`, `blockquote` and `codeBlock` (`composer.quote` is the older "Quote in the reply").
- **`⌘⇧↵` is Send later, not the editor's.** Both fields used to send on any `⌘↵`, shift or not; neither does now. A ProseMirror view keeps every `↵` and `Esc` it sees
  from the page (`preventDefault` after its own handlers), so the app's key listener, which skips what is already handled, never sees `⌘⇧↵` from the rich field:
  the composer runs `composer.sendLater` from its `onKeyDownCapture`. The format keys are fine, because the editor stops them itself.
- **A draft has no caret offset any more.** The editor's document is not the Markdown string, so an offset into one means nothing in the other. The draft keeps what the
  editor reports (`before`, the plain text before the caret in its block, and `atStart`); `@` and `/` read that, and completing one is `replaceBeforeCaret` on the handle.
- **In e2e the rich chunk is refused** unless a spec asks for it (`test.use({ richEditor: true })`): it is swapped in only while the field is empty or out of focus, which a spec
  typing right after the load would meet by chance. The composer's existing specs run on the textarea, unchanged; `e2e/composer-editor.spec.ts` covers the rich field.
- **A format key bound as an action fires wherever the person types while a composer is on screen** (`whileTyping: "composer"`), as `message.toggleAnswer` does. Inside the
  composer the editor handles and stops it; in another field it would format the composer. The set of fields that take Markdown is small (PR 3), so it is left as it is.
- **iOS hands the editor a `↵` with no modifiers.** ProseMirror lets the browser handle `↵` first on iOS and, when nothing changed, calls `handleKeyDown`
  200 ms later with a synthetic `↵`: a hardware keyboard's `⇧↵` would send. The editor reads the real key press (`handleDOMEvents`) and uses its `shift`. Found by
  running the composer spec on Playwright's iPhone emulation (WebKit), which passes next to Chromium, Firefox and Pixel; that is a hint, not the pass of decision 8.

## Build notes (PR 3, #820)
The four fields of decision 9 are on `MarkdownEditor`: New thread's first message, Send later's edit of a scheduled message, the ask note and the handoff request.
Nothing decided above changed; no new dependency. What the fields needed that the props did not have, and what the build found:
- **Four props**, each a thing the field's textarea had: `maxLength` (all four limit length; the textarea keeps the native `maxlength`, the rich field refuses an edit that makes the
  Markdown longer than it, a paste included, and lets a shorter one through: `limiting` in `rich.ts`), `minLines` (a form's field wants five lines, not two), `autoFocus` (the ask note,
  Send later's edit and the handoff request open with the caret in the field) and **`enter="newline"`**.
- **`↵` per field.** The composer is a chat: `↵` sends. These are forms, so `enter="newline"` makes `↵` continue like `⇧↵` (a paragraph; in a list an item, on an empty item it ends the list; an open
  code block still takes `↵` as a line) and only `⌘↵` calls `onSubmit`:

  | Field | `↵` | `⌘↵` | Toolbar |
  |---|---|---|---|
  | New thread, first message | a line | starts the thread (as before, from anywhere in the form) | on, five lines |
  | Send later, edit | a line | nothing (as before): Save sends | on, four lines |
  | The ask note | a line | nothing (as before): the answer is an option's button | off: a line or two on a card; the keys and the typed syntax work |
  | The handoff request | a line | nothing (as before): Ask sends | on, four lines |

  The form's own `⌘↵` handler of New thread skips an event the editor already handled (`defaultPrevented`), so it does not start the thread twice.
- **A label for a contenteditable.** `<label for>` names a form control, not a contenteditable, so the visible label is a `span` and the field is named with `aria-labelledby` (through `aria`); the
  `label` prop stays the accessible name when there is no visible label (the note). `AriaAttributes` no longer requires `role`.
- **The swap in a dialog.** A dialog's focus manager moves the focus to its popup a frame after the textarea it held was removed by the swap, which took it from the editor that had just
  taken it: typing right after the swap went nowhere. The rich field now takes the focus back for a few frames, from anything that is not a field or a control (`focusAfterSwap`), with the caret at
  the end, where a textarea given its text has it. And a field that opened with the focus (`autoFocus`) swaps until its first change, not only while empty or out of focus: Send later's edit opens
  with its text under the caret and would otherwise stay a textarea until the person left it.
- **Tests.** Each field has a spec on the rich field (a list, a code block and a link made with the toolbar, or by key and typed syntax in the note, go out as the Markdown they are; `↵` and `⌘↵`; the limit;
  the label and the error; three themes and a phone) and the same keys on the textarea. In e2e the rich chunk is refused unless a spec asks for it (`richEditor`, `e2e/fixtures.ts`, as in PR 2); the workshop refuses it
  for every group but the editor's own, so the new-thread and Send later specimens show the textarea it draws first, whenever the chunk would have arrived.
- **Not done here:** the dogfood line of #820. The owner writes a list, a code block and a link without typing syntax on the shared hub after a release; that closes #820.

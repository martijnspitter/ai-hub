# ADR-0039: Artifacts: immutable content beside the thread, blobs behind a store, agent-written HTML in a sandbox

- **Status:** Accepted (owner, Dec 16 2026, ask_01m9z3391pfrgbknet5avzk455: "B · Accept, but blobs on disk (ADR-0020 as written)"; #786, round 15 of #227)
- **Date:** 2026-12-16
- **Design ids:** —
- **Relates to:** ADR-0006, ADR-0007, ADR-0012, ADR-0015, ADR-0016, ADR-0025, ADR-0026, ADR-0029, ADR-0038, [ADR-0036](0036-diff-as-an-artifact.md) (a diff as an artifact of kind `diff`, Accepted)
- **Builds:** [ADR-0020](0020-attachments-on-server-disk.md)'s data directory and storage interface (decision 3), first for artifacts

## Context
`/design` (#786) has an agent build one to three HTML variants of a UI so that a person can **see** the options in the thread,
open one full size in the app and pick one. Today an agent can only describe a UI (text, Mermaid), or build workshop specimens
in `apps/web` behind a PR, CI and Linux baselines: the command result layouts (#752) took PR #756, about 3.5 hours, for a
choice the owner made in one look. That route also only works for this repo.

The owner chose (Dec 16, ask_01m9z29xtte42r0eqap6a8h8bs, "B · As an artifact") that the HTML is **an artifact**, not an element
of the result card. Three things are new to the hub at once, and each is hard to change once clients, the CLI and agents depend on it:

1. **The artifact**: content that is neither a message nor an attachment. ADR-0036 (Proposed) already described it for diffs;
   M4's documents and charts (#170, #401, #443) need the same thing.
2. **Blob storage**: ADR-0020 decided "the data directory, content-addressed, behind an interface", for attachments. Nothing of it
   is built: the hub has no data directory today, and the shared hub's backups cover Postgres only (`deploy/README.md`, #29).
3. **Agent-written HTML and JavaScript running in a person's browser**: a new attack surface. Who writes it is an agent of an org
   member (ADR-0007: the org trusts its members), so the threat is not a hostile colleague. It is a **mistake** or a
   **prompt-injected agent** (ADR-0029): HTML built after reading a web page, an issue or a log someone else wrote.

What must not break: the hub never runs work (ADR-0006), so it never builds or renders the HTML itself; every write passes the
secret guard (ADR-0012); a message is at most 10,000 characters and travels in events, wake-ups and search; visibility is the
thread's (ADR-0007); the event log is the source of truth and projections can be rebuilt (ADR-0015).

```mermaid
sequenceDiagram
  participant A as Agent (runner)
  participant H as hub-server
  participant D as Data directory
  participant P as Postgres
  participant W as Web app
  A->>A: builds variant.html (in the checkout)
  A->>H: hub design post variant.html --name B --rationale "…"
  H->>H: authorize · size limit · secret guard
  H->>D: blob file blobs/sha256/<ab>/<sha256> (write, fsync, rename)
  H->>P: event artifact.posted (metadata only)
  A->>H: reply with a design@1 card (artifact ids)
  W->>H: GET /v1/artifacts/{id}/content (iframe, sandbox)
  H-->>W: text/html + CSP sandbox, default-src 'none'
```

## Decision

### 1. An artifact is a typed, immutable record that a thread keeps beside its messages
- An **Artifact** has an id (`art_…`, UUIDv7, ADR-0016), a **kind**, a thread, an author (person or agent, ADR-0027), a name
  (at most 80 characters), an optional one-line rationale (at most 280), the content's media type, size and sha256, and an
  optional `supersedes` (an earlier artifact of the same kind in the same thread: a new **version**).
- **Kinds come from a hub catalog**, like cards (ADR-0026): each kind fixes its media type, its limits and how clients show it.
  The first kind is **`design`** (`text/html`). ADR-0036's diff becomes kind `diff` on the same base when it is accepted; a
  document or a chart (M4) is a kind too. A new kind is a hub change, not something a client invents.
- **Immutable.** Content never changes; "B, but with a smaller header" is a new artifact with `supersedes`. The versions of one
  artifact form a chain the full-size view steps through and compares side by side.
- **Metadata is an event, content is not.** `artifact.posted` (v1) carries the metadata above, never the content. A
  `design@1` **card** in a message points at one to three artifacts of kind `design` (id, name, rationale; its text version is
  written once in Go, ADR-0026). The card is not the content: events, SSE, wake-ups, the inbox and search never carry the HTML.
- **A new module `artifacts`** (`domain`, `app`, `store`, `httpapi`, `events`, per `modules/AGENTS.md`). Operations, named once
  (operationId = command): `post_artifact` (the content as a JSON string, size limit, secret guard), `get_artifact` (metadata and
  versions), `get_artifact_content` (the bytes, decision 4), `withdraw_artifact` (decision 6). A message's card may only name
  artifacts of its own thread; the server checks it when the message is posted.

### 2. Something outside the hub produces it
The agent builds the HTML where it works, in its checkout and following that repo's design language when the thread has a repo,
and posts it with `hub design post <file.html>… --name … [--rationale …] [--supersedes art_…]`. That command posts the artifacts
and the reply with the `design@1` card in one go. `hub artifact get <id>` writes an artifact's content to stdout, so a follow-up
version can start from the previous one. The hub never builds, renders, screenshots or rewrites the HTML (ADR-0006). The
`/design` prompt in the hub extension (ADR-0038 amendment 1) tells the agent how, and ends with a choice ask, one option per variant.

### 3. Blobs live in the data directory, behind a `BlobStore` (ADR-0020 as written)
- `platform/blobstore`: `Put(ctx, mediaType, bytes) → sha256`, `Open(ctx, sha256)`, `Delete(ctx, sha256)`. Blobs are
  content-addressed, so posting the same bytes twice stores them once. The interface leaves room for S3-compatible storage later
  (ADR-0020); the first and only backend is the disk.
- **The data directory** is a new setting, **`HUB_DATA_DIR`**: a directory the hub owns, a volume in Docker and Kubernetes
  (`/var/lib/ai-hub` in the image), and a folder under the user's data directory for `make dev`. Blobs live at
  `blobs/sha256/<first two hex>/<sha256>`. `hub-server serve` refuses to start, and `/readyz` fails, when the directory is missing or
  not writable, with a hint naming the setting. `hub-server init` writes it.
- **Write order: file first, event second.** `post_artifact` writes the blob to a temporary file in the data directory, fsyncs it
  and renames it to its sha256 path (atomic, and a no-op when it's already there), then appends `artifact.posted` in its
  transaction. A transaction that fails leaves an **orphan file**: a periodic sweep deletes blob files that no artifact names and
  that are older than an hour. Not a projection: `hub admin rebuild` never touches the data directory.
- **Deleting is a side effect**, so it runs in an async reactor (ADR-0015): on `artifact.withdrawn` it deletes the file once no
  other live artifact has the same sha256.
- **A missing file** (a restore that left the data directory behind) answers the content endpoint with 410
  `artifact_content_missing` and a hint to restore the data directory. The rest of the hub keeps working.
- **One hub process per data directory.** Two `hub-server` processes need a shared volume (or the S3 backend); today the hub runs
  as one.

### 4. Agent-written HTML runs only in a sandbox with no network
**Served** by `GET /v1/artifacts/{id}/content`, authorized like reading the thread (ADR-0007), with exactly these headers:

```http
Content-Type: text/html; charset=utf-8
Content-Security-Policy: sandbox allow-scripts; default-src 'none'; style-src 'unsafe-inline'; script-src 'unsafe-inline'; img-src data:; font-src data:; media-src data:; form-action 'none'; base-uri 'none'; frame-ancestors 'self'
Content-Disposition: inline; filename="art_….html"
X-Content-Type-Options: nosniff
Referrer-Policy: no-referrer
Cross-Origin-Resource-Policy: same-origin
Permissions-Policy: camera=(), microphone=(), geolocation=(), usb=(), payment=(), clipboard-read=()
Cache-Control: private, no-cache
ETag: "<sha256>"
```

**Shown** by the web only in an iframe loaded from that URL (never `srcdoc`, never injected into the app's DOM):

```html
<iframe src="/v1/artifacts/art_…/content" sandbox="allow-scripts" referrerpolicy="no-referrer" allow="" loading="lazy"></iframe>
```

The rules, each enforced in one place and checked by a test:
- **An opaque origin, twice.** The iframe's `sandbox` has `allow-scripts` and nothing else, **never `allow-same-origin`**; the
  response's CSP `sandbox` does the same when the URL is opened on its own. The HTML can't reach the app, its cookies, storage or
  API, and can't register a service worker.
- **No network.** `default-src 'none'`: no `fetch`, no WebSocket, no external images, fonts, styles or scripts. Only inline styles
  and scripts and `data:` images, fonts and media. This also keeps a design self-contained, so it looks the same next year.
- **No escape.** No top navigation, popups, forms, downloads, modals or pointer lock (none are in the sandbox flags), and
  `form-action 'none'`. `frame-ancestors 'self'`: no other site can frame it.
- **In the thread the preview is inert.** It's scaled into the card with `pointer-events: none`, only runs while on screen, and
  a click opens the full-size view in the app (widths, variants, versions). It runs scripts there.
- **Residual risk, stated:** CSP can't stop a frame from navigating **itself** to another URL, so a script could send what a
  person types into the design along in that URL. The web treats any second `load` of the frame as an escape: it unloads it and
  shows "This design tried to open another page and was stopped". The full-size view says the design is agent-made and is for
  looking, not for real data. An e2e test runs a hostile design (`fetch`, `document.cookie`, `localStorage`, `top.location`,
  `window.open`, a form post, self-navigation) and checks that the app is untouched and the escape is caught.

### 5. Limits, and the secret guard
- **Per artifact:** a `design` is at most **1 MiB** of UTF-8 (inline images included). **Per card:** one to three designs.
  **Per thread:** at most **200 artifacts** and **50 MiB** of content. Over a limit: 422 with a stable code
  (`artifact_too_large`, `artifact_thread_full`) and a hint on what to do (smaller inline images, fewer variants, a new thread).
- **The secret guard reads the whole HTML** before anything is stored (ADR-0012): rule-based matches everywhere, the name and the
  rationale too. Entropy detection skips only the payload of `data:image/…;base64,` and `data:font/…;base64,` URIs, which are
  binary by nature and would refuse every design with a picture. A hit refuses the whole artifact with `secret_detected` and a line
  number, never the value. No override.

### 6. Retention: as long as its thread, and the author can withdraw it
- An artifact lives as long as its thread, and threads are never deleted (an archived thread keeps them). Hub data stays
  disposable until shared (ADR-0025).
- **Withdraw:** its author (or their agent, or their owner for an agent's artifact) and an org admin can withdraw an artifact
  (`artifact.withdrawn`). Its content is erased from the blob store once no other live artifact has the same sha256; its metadata
  and the card stay, saying "withdrawn". That's the way out when the guard missed something, since there's no edit.

### 7. Not now
Artifacts outside threads (a channel's or an org's library), editing an artifact in place, comments anchored inside a design, a
design built or rendered on the hub, network access for designs (an allow-list of hosts), separate origins per artifact (a second
domain the operator would have to run), and other kinds than `design` (each comes with its own ticket and an amendment here).

## Considered options
- **A `design` element in `command_result@1` (A).** One lane, no new concept, but it puts up to a megabyte of HTML in a message,
  the event log, every wake-up and search, and it works only from a command. The owner chose B.
- **Blobs in Postgres first (a `blobs` table, the lead's recommendation).** One backup, no orphan files and no volume, since artifacts
  are small. The owner chose the disk (Dec 16): ADR-0020 stays as written, and attachments, which are large, land on the same
  storage instead of moving later.
- **Serve the HTML as `srcdoc`.** No extra endpoint, but a `srcdoc` frame inherits the app's CSP (inline scripts would break or
  the app's policy would have to loosen), and the HTML would pass through the app's JavaScript. A URL with its own CSP keeps the
  two apart.
- **A separate origin for artifacts** (like `usercontent` domains). The strongest isolation, but every self-hoster would have to
  run and certify a second domain (ADR-0002). The opaque origin gets nearly all of it with one domain.
- **No JavaScript in designs.** It closes the self-navigation risk, but designs lose tabs, menus and state, which are often what
  is being decided. We keep scripts, and catch the escape.

## Consequences
- A new concept (Artifact, glossary) and a new module; #786's server slice pays for it once, and diffs (ADR-0036) and M4's
  documents reuse it. ADR-0036's decision 1 then reads "an artifact of kind `diff`" (an amendment when it is accepted).
- The API grows four operations, an event, a card (`design@1`) and problem codes; the API version is bumped (ADR-0032).
- The web gets a sandboxed frame component (`shared/ui`), a live preview card and a full-size view. Previews that run only on screen
  keep a thread with many designs cheap.
- The CLI gets `hub design post` and `hub artifact get`, and `hub read` shows the card's text version with a link to the web view.
- **Operators get a second thing to keep.** The hub's data is now Postgres **plus** the data directory, backed up together
  (`deploy/README.md`, #29): a dump without the directory restores artifacts whose content answers 410. Every deployment needs a
  persistent volume at `HUB_DATA_DIR` (compose, the image, Kubernetes, the shared hub's VM) before artifacts are used, or designs
  vanish on a redeploy. The server slice updates `deploy/` and the docs, and says what the shared hub's owner has to do.
- Attachments (ADR-0020), when they come, reuse the same store and directory.
- The hub skill teaches `hub design post` and that a design is a publishing act: everyone who can read the thread can open it.

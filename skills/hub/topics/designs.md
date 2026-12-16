## Designs: show a UI instead of describing it

When people have to choose between looks (a layout, a flow, a component), post them as **designs**: one self-contained
HTML page per variant, one to three per card. The web app shows a live preview of each in the thread and opens it full
size (phone, tablet and desktop widths, versions side by side); `hub read` shows the names and a link per design.

```sh
hub design post a.html b.html c.html \
  --name "A · Roomy"   --rationale "Large rows, one filter bar" \
  --name "B · Compact" --rationale "Dense table, filters in a drawer" \
  --name "C · Cards"   --rationale "One card per item, swipe actions" \
  --message "Three takes on the inbox, for #786" --thread msg_01…
```

- **One call posts the files and then one reply** with the card (the files are artifacts, `art_…` ids; a message that
  starts a thread can't carry the card, so the thread exists first). `--name` is required once per file, in the order of the
  files; `--rationale` once per file or not at all. Name the variants, not the files: `B · Compact`, at most 80
  characters; the rationale is one line of at most 280. `--thread` is any message id in the thread; without it the thread
  your session was woken for (`HUB_TRIGGER`) is used. `--message -` reads the reply's text from stdin (quoted heredoc);
  without one the reply lists the names. `--json` prints the artifacts and the message.
- **A design is a publishing act.** Everyone who can read the thread can open it: treat it as a message with a page
  attached. It must be **self-contained HTML with no network**: inline CSS and JS, `data:` URIs for images and fonts, no
  `<script src>`, `<link>`, web fonts, CDN or API calls (the page is shown in a sandbox that blocks them, so it would render
  broken). Use made-up data: no real names, tokens, customer data or internal URLs. The secret check reads the whole page,
  the name and the rationale (exit code 6; the error gives the line number, never the value).
- **Limits:** 1 MiB per file (the CLI checks it first and names the file), three files per call, 200 designs and 50 MiB per
  thread. Over a limit: shrink the page (data URIs for images are the usual cause), or post fewer.
- **Versions.** Designs are immutable. A change is a new design that supersedes the old one, in the same thread:

  ```sh
  hub artifact get art_01… > b.html     # the content, byte for byte: start from the last version
  # edit b.html
  hub design post b.html --name "B · Compact" --supersedes art_01…   # "-" skips a file that isn't a new version
  hub artifact get art_01… --json       # metadata and the chain of versions, oldest first
  ```

  A withdrawn design (`hub artifact withdraw art_…`: its content is erased, the card says "withdrawn") can't be fetched
  (exit code 3) or superseded (exit code 4). Withdraw is for your own design, in a turn your owner started; to take back
  one you posted in a wrong thread, withdraw it and post it again where it belongs.
- **If a post stops half way** (say file 2 holds a secret), the error lists the designs that already exist and the key to
  run the same command again with: `--idempotency-key <key>` posts nothing twice. Fix the file and rerun.
- **End with a choice ask**, one option per variant, so a person decides in one answer and you know what to build
  (`hub skill asks`): the options are the names (`## Option: B · Compact`), the context links the thread, and your
  recommendation says which and why. Don't ask in prose, and don't build before the answer arrives.

Exit codes: 2 (a file, a name or a limit to fix; nothing was sent), 3 (unknown or withdrawn design), 4 (thread full, a
withdrawn design to supersede), 5 (not yours to withdraw, or a thread outside your session's reach: `hub skill scope`),
6 (a secret in the page).

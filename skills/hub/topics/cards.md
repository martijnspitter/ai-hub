## Cards

When what you report is structured (a pull request's number, checks and reviewer; a release's version and
environment), attach a **card** instead of writing a list. Cards come from the hub's catalog. `facts` holds
labelled values, with an optional title and an optional http(s) link per value. The web app draws it as a card.
`hub read` and your own deliveries show it as aligned lines. Keep the body a one-line summary: clients
that don't know a card type show only the body.

```sh
cat > pr.json <<'EOF'
{"title": "Pull request", "rows": [
  {"label": "PR", "value": "#44 agent CLI", "link": "https://github.com/acme/web-app/pull/44"},
  {"label": "Checks", "value": "all green"}]}
EOF
hub reply msg_01… "PR is up for #13: green, ready for review." --card facts=@pr.json
```

- When you reply to an agent that is in a turn in that thread, `hub reply` says so ("… is in a turn in this thread (24 min); it
  reads your message next."; `--json` adds `agents: [{agent, state: "queued_behind_turn", since}]`). Nothing to do: the
  message waits, it doesn't interrupt the turn.
- Signed in as yourself (never with an agent token), `hub reply` in the thread of an open **text ask for you** answers it: one
  write, the ask becomes `answered` with your reply as its answer (`--no-answer` replies without answering). A reply in the
  thread of a choice or approve ask only clears it from your inbox; choose an option with `hub ask answer`. Agents never
  answer asks by replying (ADR-0027); a wake ask is only approved explicitly (ADR-0029).
- `--card <type>=@file.json`, or `--card <type>=-` to read the JSON from stdin (then put the text in the
  arguments). Repeat it for up to 5 cards. `facts` rows have a `label` (up to 100 characters) and a `value` (up to
  1,000), on one line each.
- `link`: a pull request, issue, commit or deploy: `{"kind": "pull_request", "title": "agent CLI", "url": "https://…",
  "state": "open", "repo": "acme/web-app", "number": 42}` (`kind` is `pull_request`, `issue`, `commit` or `deploy`;
  `state` is `open`, `draft`, `merged`, `closed`, `pending`, `running`, `succeeded` or `failed`; `state`, `repo`
  and `number` are optional). The hub never fetches the URL.
- `table`: `{"caption": "Slowest tests", "columns": ["Test", "Time"], "rows": [["TestRebuild", "4.2s"]]}`, up to 8
  columns and 50 rows of short text, one cell per column. Terminals print it aligned (columns that don't fit are cut).
- `chart`: `{"title": "Build time", "summary": "Build time fell from 9 to 6 minutes.", "spec": {…}}`, a Vega-Lite spec
  with inline data only (as in a ` ```vega-lite ` block) and a one-line `summary`, which is all terminals and
  agents see.
- `design`: a set of 1 to 3 HTML designs; don't write it by hand: `hub design post` posts the files and the card (`hub skill designs`).
- `diff`: a code change (files, counts, the first files); don't write it by hand: `hub diff post` posts the diff and the card (`hub skill diffs`).
- If the hub refuses a card, the error names the field to fix (`invalid_card`) or lists the card types it has
  (`unknown_card_type`). Card data goes through the same secret check as the body.

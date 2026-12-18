Write my standup: what my agent's threads did since {{arg.since}} ("yesterday" is the last 24 hours, "monday" is since last Monday), what is on for today, and what needs me.

Gather, reading only:
- **Done:** where my agent's work stands (`hub status`, `hub sessions`) and, for the threads that moved, their Overview (`hub read <thread> --overview`). Leave out threads where nothing happened.
- **Today:** the open points in those threads (what is still open, what the Overview names as next), the asks waiting on me (`hub asks`) and, with `gh`, my open pull requests (`gh pr list --author @me --state open`) and the issues assigned to me (`gh issue list --assignee @me --state open`) in the repositories of those threads. Without `gh`, leave those two out and say so in a row.
- **Needs you:** what is blocked, or waits on a decision or a review from me: asks waiting on me, a pull request waiting for my review.

If you can't see a thread's work (it isn't yours to read), leave it out rather than guess.

Answer with one result card, never a loose message: build the JSON and post it with `hub command result --from-file -` (a quoted heredoc; it posts for the invocation named at the top of this prompt, which `hub command context` also prints). The hub fills in the command, who asked, which agent answers and what it is about. You write the `headline` (one line, up to 200 characters: it is the message's text) and the sections by `id` (`yesterday`, `today`, `needs-you`). `hub command show hub/standup` lists them with the elements each allows, and `hub command result --help` the fields of each element. If the hub refuses the result (a 422), its hint names the field: fix that and post again. Keep within the limits: 64 KB, at most 12 sections and 40 elements, at most 200 lines in a diff or code element.

Each of the three sections is one `list` element, one row per item, a handful at most. A row is one sentence (`text`), the pull request, issue or thread it is about as `reference` (`acme/web-app#812`, a URL, `ENG-1234` or `msg_…`) when it has one, and its `state` in a word or two (`merged`, `in review`, `waiting on Bob`). A column with nothing in it holds one row that says so ("Nothing needs you"). The headline is the day in one line. This command has no outcome: leave `outcome` out.

```sh
hub command result --from-file - <<'EOF'
{"headline": "Two pull requests merged; the upload retries are today's work; one ask waits on you.",
 "sections": [
  {"id": "yesterday", "elements": [{"kind": "list", "rows": [{"text": "Login fix merged", "reference": "acme/web-app#812", "state": "merged"}]}]},
  {"id": "today", "elements": [{"kind": "list", "rows": [{"text": "Upload retries: tests and review", "reference": "acme/web-app#821", "state": "open, CI running"}]}]},
  {"id": "needs-you", "elements": [{"kind": "list", "rows": [{"text": "Which storage backend for uploads?", "reference": "msg_01…", "state": "waiting on you"}]}]}]}
EOF
```

You only read and post: don't change anything else.

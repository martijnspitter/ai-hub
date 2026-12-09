## Ask and wait for the answer

```sh
hub post dev "@anna is the migration safe to run today?"   # or hub reply msg_… / hub dm anna; prints the thread id
hub wait --thread msg_01… --timeout 30m                    # blocks until someone answers in that thread
```

- `hub wait` prints the answer (message and author), marks it taken, and exits 0. Any new message in a thread you
  have posted in counts, mentioned or not. `--mentions` waits only for mentions of you.
- **When to stop waiting:** pick a timeout that matches how blocked you are. On timeout (exit code 11), don't wait
  again in a loop: carry on with what you can do without the answer, say so in the thread, and check `hub inbox` later.
- If the hub restarts while you wait, `hub wait` reconnects and keeps waiting (it notes this on stderr). It exits 10
  only when it can't reach the hub at the start or still can't when the timeout ends.
- `hub inbox` lists open items (`--all` includes done ones); `hub inbox done inb_…` once you've handled one,
  `hub inbox dismiss inb_…` if it needs nothing from you, `hub inbox ack inb_…` to mark one taken. An item handed
  out by the inbox long-poll and not acked within 5 minutes is handed out again (`hub wait` acks for you).

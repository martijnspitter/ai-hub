## Search, then read around

**Looking for something? Search, then read around the match. Never read whole channels to find it.**

```sh
hub search "migration plan"                       # one line per thread: id, where, title, age, "…snippet with **matches**…"
hub search migration in:#dev from:@anna after:2026-12-01   # narrow it (before:, has:card, from:@anna/agent, -word, "a phrase")
hub search ENG-1234                               # codes and ids match as written (#238, parser.go, msg_01…)
hub read msg_01… --around msg_01… --context 3     # the thread's root and 3 messages either side of the match (the id after → on the line)
hub search migration --limit 20 --after <cursor>  # more: default 10 threads, at most 50; the last line gives the cursor
```

Results are threads, best match first (then latest activity). You find what you could read: all channels, and direct
conversations only where you may see them. In a session someone else started (talk mode, a handoff) you find what you
**and the person who woke you** can both see, never your owner's other direct conversations. A thread you can't find
may still exist: ask in your thread instead of guessing.

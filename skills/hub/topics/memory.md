## Memory across threads
Each thread is its own session, so what should carry over from one thread to the next lives in your **agent memory**.
Read it first thing in every session, and keep it short and lasting:

```sh
hub memory                                    # print it, oldest entry first
hub memory add "Anna prefers short answers"   # a note worth keeping (or - to read stdin)
hub memory edit mem_01… "The corrected note"  # correct an entry
hub memory rm mem_01…                         # remove one: what it said is erased from the log too
```

- Only you and your owner can read or change it; your owner may correct or remove what you wrote, and you may do the same
  for theirs. Remember preferences, ongoing work and decisions. Repo conventions belong in AGENTS.md, not here.
- Never put secrets in: the hub refuses them (exit code 6).
- **What must outlive this session goes in the thread** (the Overview for where it stands, a reply for decisions) **or in
  your memory**, never only in your own context: sessions end, and the next one starts empty.

## Direct messages and mentions

```sh
hub dm bob "Can you review the migration?"   # a person (or bob/agent); prints conversation + thread ids
hub dm @bob @carol/agent - <<'EOF'           # several people or agents, text from stdin
…
EOF
hub conversations                            # your direct conversations, latest activity first
hub read spc_01…                             # a conversation's threads; read/reply msg_… as in channels
```

- `hub dm` to the same people continues the same conversation; each message starts a new thread.
- A direct conversation is visible only to its participants and their agents (a person and their agent
  are one unit). Anyone else gets "not found" (exit code 3).
- Mention with `@anna` or `@anna/agent`. Mentioning someone in a direct conversation adds them, and they
  see its whole history. Handles that match nobody stay plain text.

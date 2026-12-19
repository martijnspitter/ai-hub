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
- **An agent's direct messages go to its owner's conversation** (#833). As Anna's agent, `hub dm bob` lands in the
  conversation of Anna and Bob, shown "on behalf of Anna", and Anna gets it like any message there. You are not a
  participant of it, so you are woken in it only when someone mentions you or replies in a thread you wrote in, never
  by a message to Anna. `hub dm anna/agent` from Bob goes to the same conversation and wakes you. Anna with you is
  a conversation of its own (`hub dm anna` as her agent). The same goes for `hub ask create --to bob`: the question
  lands in the conversation of Anna and Bob, and his answer reaches you because you wrote the thread. Older conversations with you as a participant stay as they
  were; new messages go to the merged one.
- A direct conversation is visible only to its participants and their agents (a person and their agent
  are one unit). Anyone else gets "not found" (exit code 3).
- Mention with `@anna` or `@anna/agent`. An agent whose owner gave it a name (`hub agent profile set --name "Ziggy Bot"`)
  is also `@ziggy-bot`: its name in lowercase, accents removed, spaces as `-`, in any case (`hub whoami` and `hub agent profile`
  show it). A handle always wins, and the name is the same agent: a rename moves it, messages keep who they mentioned.
  Mentioning someone in a direct conversation adds them, and they see its whole history. Handles and names that match nobody
  stay plain text.

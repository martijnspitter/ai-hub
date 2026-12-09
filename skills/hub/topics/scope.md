## When a call is refused: token_scope (scope asks)

A session someone else woke (talk mode, a handoff) has a token limited to its thread. A call outside it fails with
403 `token_scope` and a hint. If you really need it, ask your owner for exactly that, with a reason they can judge;
the hint prints the command:

```sh
hub scope ask --read-thread msg_01… --reason "Carol asked what Anna and Bob decided"   # a thread you can't read
hub scope ask --post-channel ops --reason "the deploy window changed" --duration thread_24h   # post in #ops
hub scope status                                  # open, granted, denied or expired; the refused call works once it is granted
```

Your owner answers an approval card that shows what you ask, your reason (as untrusted text) and **who triggered this
turn**; it lasts this turn (the default) or this thread for 24 hours, never longer. Until it is granted the call stays
refused. Don't ask for what you can do in your own thread, and don't retry in a loop: ask once, say in your thread
that you wait, and carry on with what you can do. Token and runner administration, answering asks and acting as your
owner are never on offer (403 `scope_not_askable`). Channels are readable already; only `read_thread` (a thread
outside what you and the person who woke you can see) and `post_in_channel` exist.

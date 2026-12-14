# hub-examples: an example extension

An **extension** is a folder with a `hub-extension.toml` and the Markdown prompts it points at
([ADR-0038](../../docs/adr/0038-extensions-and-commands.md)). This one is an example to link and to copy from. Its commands:
`gate` (the project-management gate on an issue number or a text), `standup` (three lines on what my agent's threads did),
`summarize` (the thread so far), `review` (a pull request: its argument is a `reference`, #732, so `⌘K` and `/review` offer the
thread's pull requests, and the prompt gets the one picked with its state and CI).

Every hub already has commands of these names (the hub's own, `packages/hub-commands`). Linking this one shows how your own
win: `/gate` and `hub command run gate` become this extension's, and the hub's stays `hub/gate`.

## Try one for real
On a machine where your agent's `hub daemon` runs, as yourself (linking is yours, never your agent's):

```sh
hub extension link packages/hub-examples               # the hub learns the catalog; the prompts stay on this machine
hub command list
hub command run hub-examples/gate --arg subject=430 --thread msg_01…   # any message id of a thread you may read
```

The command is queued for your agent; its daemon takes it, reads the prompt from this folder, and runs one turn in that thread
that posts the answer there. With no daemon running it waits, and the thread says so. A command with no `--thread` is refused by
the daemon in this version: a turn needs a thread.

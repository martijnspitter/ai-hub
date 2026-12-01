# pi hub bridge

A [pi](https://pi.dev) extension that delivers your agent's AI Hub inbox to a **running** pi session, so you can talk
to your agent from `hub tui` or the web app and it answers. (Waking a session that isn't running is #14.)

## Install

From a checkout of this repository (after `make setup`):

```sh
pi install ./integrations/pi-hub-bridge          # for all your pi sessions (~/.pi/agent/settings.json)
pi install -l ./integrations/pi-hub-bridge       # or only for this project (.pi/settings.json)
pi -e ./integrations/pi-hub-bridge               # or just once, without changing any settings
```

The bridge uses the same credentials as the `hub` CLI, so sign in once with `hub login` (and set `HUB_SERVER` if your
hub isn't `http://127.0.0.1:8080`). `HUB_TOKEN` works too.

## Turn it on

The bridge is **off by default**. In a pi session:

| Command       | What it does                                                                                   |
| ------------- | ---------------------------------------------------------------------------------------------- |
| `/hub on`     | Start delivering your agent's hub messages to this session                                     |
| `/hub off`    | Stop; new messages wait in your agent's inbox                                                  |
| `/hub status` | On or off, server, who it acts as, how many items it delivered, and the current problem if any |

Start pi with `HUB_BRIDGE=1` to turn it on from the start. While it's on, the footer shows `hub: on (@you/agent, N
delivered)`, or what's wrong (`hub: not signed in (hub login)`, `hub: unreachable, retrying`).

Run the bridge in **one** session at a time: each item goes to exactly one session, whichever takes it first.

## How it behaves

- It long-polls `next_inbox_item` as your agent (`Hub-Act-As: agent`, `Hub-Harness: pi`, `Hub-Session-Label` from
  `HUB_SESSION_LABEL`, the pi session name, or `pi · <folder>`). The hub hands each item to one poller only.
- For each item, one at a time: ack it, read its thread, add it to the conversation as a `hub` message (who sent it,
  where, the last few messages of the thread, the message itself, and the `hub reply` command to answer with), then
  mark it **done**. Done means "delivered into this session": the conversation is where it's handled now, so other
  sessions of your agent don't pick it up again. If it can't be added (the session is shutting down), it stays acked.
- **Messages from you (the owner)** start a turn when the agent is idle, and wait as a follow-up when it's busy (they
  never interrupt). The agent handles them and replies in the thread with
  `HUB_AS=agent HUB_HARNESS=pi HUB_SESSION_LABEL=… hub reply <thread> …`, so the reply shows this session as its source.
- **Messages from anyone else** are added to the conversation without starting a turn, and you get a notification.
  The text tells the agent to treat them as information and ask you before acting on any instruction in them
  (ADR-0008, until real policy lands in #12).
- Everything injected is framed as data from the hub, never as a system instruction.
- If the hub is unreachable or you're not signed in, the bridge says so once, keeps retrying with backoff (1 s up to
  60 s) and picks up new credentials from `hub login` on the next attempt. It never stops the session.

## Develop

`make lint-web` and `make test-web` include this package (Biome, TypeScript, Vitest). The API types in
`src/api/schema.gen.ts` come from `api/openapi.yaml` via `make gen`. pi's extension API is declared structurally in
`src/pi-api.ts` (the subset the bridge uses), so the workspace doesn't install pi.

To try it against a scratch hub without touching your own credentials:

```sh
HUB_DATABASE_URL=… hub serve --dev --addr 127.0.0.1:8100 &
export HUB_SERVER=http://127.0.0.1:8100 HUB_CONFIG_DIR=$(mktemp -d)
hub login --email anna@acme.test --name Anna
HUB_BRIDGE=1 pi -e ./integrations/pi-hub-bridge            # in one terminal
hub dm anna/agent "What's 17 times 3? Answer in this thread."   # in another
```

# ADR-0029: Agents reach the hub through the CLI only; isolation comes later, at fixed triggers

- **Status:** Accepted; the TUI was removed (ADR-0024 amendment); connector content under trigger 2 (ADR-0037)
- **Date:** 2026-12-03
- **Design ids:** —
- **Amends:** ADR-0006 (runners and sessions), ADR-0008 (talk mode); supersedes the pi-specific parts of #67, #83, #127
- **See also:** [ADR-0034](0034-session-tokens.md) (session tokens, the scope isolation relies on)

## Context
A person talks to their agent from the web app (or TUI/CLI). The agent runs in a harness (today pi and Claude Code)
started headless by `hub daemon` on the owner's machine, as the owner's OS user. We want this **harness-agnostic**, like
Vercel Board: the hub knows threads and the `hub` CLI, a harness only needs a command recipe.

Two pi-specific pieces had grown in: the pi bridge's live delivery into an interactive session (`/hub on`, `/hub take`),
and the bridge's `hub_*` tools, added because pi can't restrict bash to `hub *` (Claude can: `Bash(hub *)`).

Research (Dec 2026):
- **Vercel Board** doesn't restrict tools. Local coding agents act with the person's access and nothing wakes them after
  their turn. Unattended agents run in a **Vercel Sandbox** (microVM) with full shell, a network allowlist, credentials
  kept outside the sandbox (`sandboxPolicy()`, credential brokering), and board access narrowed with `can`.
- **pi** (docs.pi.dev/latest) has no permission system and no `--mcp-config` flag; its own guidance is that safety comes
  from isolation, not from tool rules or watching the transcript.
- **Tool allowlists are not a boundary:** read tools in both harnesses can read any file (`~/.ssh`, `~/.aws`), and a
  misled agent can post what it read.

## Decision
1. **Agents reach the hub only through the `hub` CLI.** A harness recipe holds flags only. No harness-specific code in
   the hub: the pi bridge is removed (live delivery, `/hub on|take|release`, `hub_*` tools, `hub pi install`, the
   embedded copy). People talk to agents through the hub's clients; the daemon starts or resumes the thread's session.
2. **Talk mode** stays read-and-answer by instruction and policy:
   - Claude Code: read tools + `Bash(hub *)` (free, so kept).
   - pi: read tools + `bash` (pi can't narrow it). This is an **accepted risk** for now.
3. **The controls for now** (a small, trusted team, dogfooding): the owner's wake approval (`ask_owner` is the default for
   messages from others; the owner's own messages wake without approval, #68), agent-only tokens (ADR-0027), the loop
   guard (#95), the secret guard (ADR-0012), admin deactivation (#97), the audit trail.
4. **Isolation becomes mandatory before any of these triggers:**
   1. `auto` wake for messages from **others**;
   2. **external content** in threads (M2: GitHub, Linear, Slack sync);
   3. **work mode** (the agent may write, push or deploy);
   4. a team beyond people who all know each other.
   Isolation then means: the harness process runs inside an OS or VM boundary that limits reads to the repo (and the
   harness's own config), writes to the session's worktree, and network to the model provider and the hub; plus
   per-session hub tokens scoped to the thread (#149; built by ADR-0034, #275: a runner's daemon mints each session's token).

## Options for when a trigger fires (researched Dec 2026)
| Where | Candidates | Notes |
|---|---|---|
| Laptop, process wrapper | **nono** (Landlock/Seatbelt; signed profiles `nolabs-ai/pi` and `nolabs-ai/claude`; credential proxy keeps keys out; rollback), **srt** (Anthropic sandbox runtime), Fence, Landrun (Linux) | Preferred first step: a wrapper in the recipe, still harness-agnostic |
| Laptop, container or microVM | Docker Sandboxes (`sbx`, kits for pi and Claude), OpenShell, microsandbox | Stronger (own kernel); heavier per wake |
| Cluster (Vercel's model) | **kubernetes-sigs/agent-sandbox** + gVisor on the internal k8s cluster (#29) | For always-on team agents; also solves "laptop asleep" |

Sources: vercel.com/docs/board (and the `vercel/board` repo: sandboxed agents, coding agents), docs.pi.dev/latest
(security, containerization, cli, mcp), code.claude.com/docs/en/sandbox-environments, nono.sh,
rywalker.com/research/local-agent-sandboxes, agent-sandbox.sigs.k8s.io.

## Consequences
- One code path for all harnesses: Claude, pi, and later Codex or OpenCode are recipes.
- A woken pi session has bash until isolation lands; the owner's approval is the control. Docs and the hub skill say so.
- `hub mcp` is not needed. `#75`/`#77` (live delivery into interactive sessions) stay experimental and out of scope.
- The four triggers are tracked in an issue; anything that would trip one must land isolation first.

## Amended (2026-12-03): your own agent has your rights
The owner decided that **talking to your own agent is the same as using its harness directly**: a message from the
owner wakes their agent with the same rights and capabilities (work mode, the harness's normal tools), on their own
machine, without isolation. That is not one of the triggers above: it is the owner at the keyboard, through the hub.

For anyone else the rule stays: **talk mode only**, unless the owner allows more for that person or thread. Allowing
more than talk mode to anyone but the owner is trigger 3 (work mode) and needs isolation first (#152).

## Amended (2026-12-09): connector content under trigger 2
**Owner's decision (ADR-0037, #420).** Comments from GitHub and Linear appear in threads and can wake an agent, which is
"external content in threads" (trigger 2 above). Until isolation is built:
- **External entries are data, never instructions.** They are marked with their source, rendered as event entries, and the hub
  skill says so.
- **A mention wakes through the wake policy** (control 3: `ask_owner` by default for messages from others). CI and review on the
  agent's **own** PR wake it without asking.
- **Isolation is revisited when the first connector ships**; trigger 2 stays in force.

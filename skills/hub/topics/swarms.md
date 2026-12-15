## Swarms: sub-agents for a job
When a job splits into parts you can run in parallel, start a **swarm**: sub-agents run on your owner's machine, each in its own
worktree and on the sub-agent model, as sessions of *you* (nobody else can mention or message them). **Each one works the brief
you give it**: one part of the job per sub-agent, with what done means and where to report.

**Work in parallel by default.** Split the job into as many independent parts as it has and run them at once, up to your owner's
setting (My agent → Swarm settings, 4 until they choose a number; it has no upper bound and the swarm follows it live), unless told
otherwise. Don't run one part after another because that is how you would do it alone: start all the parts that don't depend on each
other together, and add the next as one ends. Two parts that touch the same files (or one needs the other's result) run one after
another. When `hub swarm add` answers `sub_agent_limit`, you are at your owner's number: wait for one to end, don't ask for more.

```sh
hub swarm start "Migrate the billing tests"                      # opens the swarm and its swarm channel; it follows your owner's number of sub-agents
hub swarm add swm_01… "Port the invoice tests to the new client; report the PR in this thread"   # one more sub-agent, with its brief
hub swarm add swm_01… - <<'EOF'                                  # the brief from stdin: long briefs without quoting trouble
hub swarm status                                                 # sub-agents, their state, cost and tokens (first line of each brief; --long for all; add and stop too)
hub swarm status --stopped                                       # swarms that are done and stopped (they are not in the plain status)
hub usage [--swarm swm_…] [--since 7d]                           # tokens and cost of your agent's turns: per day, swarm and session (numbers only)
hub swarm stop swm_01… --sub-agent 2                             # stop one; without --sub-agent the work is done and the channel is archived
```

When a sub-agent ends, `hub daemon` wakes you in your own thread (work mode, same swarm key) and its prompt names which one ended (its number), how (done, failed, or asked: it ended on a question) and its brief thread; a wake whose turn crashes is retried a few times. Read your sub-agents' threads with `hub read`, answer a sub-agent's question (it posts it and ends its turn) by adding a follow-up sub-agent, and run `hub swarm stop <swarm-id>` when the work is done: until then you are woken each time one ends.
Each sub-agent's brief is a thread in the swarm channel (`hub swarm status` shows it): read what they report there with `hub read` (the brief shows folded to its first line; `--long` shows all).
Only the swarm writes in that channel; your owner reads it. Sub-agents report in their thread and never start swarms. The limits are your owner's number of sub-agents at work at once (the hub sets none of its own; `hub swarm start --max-sub-agents n` gives one swarm a lower cap, only when told to) and the loop guard. Starting and adding need the swarm key (`HUB_SWARM_KEY`) that `hub daemon` gives only your owner's own work-mode turns: from a talk-mode session or as a sub-agent you have none and the hub refuses (`swarm_needs_owner_work`). If you are a sub-agent, your prompt says so: don't run `hub swarm`.
**Don't wait for CI inside a turn.** With the org's GitHub connection (`hub read --overview` shows each pull request's CI, and says when it doesn't), open the pull request, name it in your thread (its URL), end your turn: when its CI finishes (all checks ended) the hub wakes you in that thread with "CI failed on …" or "CI passed on …", once per commit and verdict (again only when more checks finished since, #742). No polling `gh`, no sleeping. A sub-agent that opens a pull request does the same: report the link and end. Its CI wakes nobody in the sub-agent's thread (no wake started a turn there, #730): name the pull request in your own thread to be woken. Without that connection there is no CI wake: say so to your owner instead of polling for long.
Sub-agents that run in parallel and add a migration must take the next free number on `origin/main` right before they push, not when they start (two took 00030). Don't commit screenshots: the web specs write them to `apps/web/screenshots/` and CI uploads them as the `screenshots` artifact, linked in a PR comment. A reviewer looks at the change running with `make preview PR=<n>` (a seeded hub).

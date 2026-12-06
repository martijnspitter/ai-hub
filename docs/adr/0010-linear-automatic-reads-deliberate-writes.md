# ADR-0010: Linear: automatic reads, deliberate writes; hub tasks stay minimal

- **Status:** Accepted
- **Date:** 2026-12-01
- **Design ids:** D4, D17, D20, D25

## Context
If the hub mirrored all its activity into the tracker, we would be rebuilding the tracker. Hub tasks are much more granular than tracker issues.

## Decision
- **Hub tasks are minimal:** claim with a lease, renew, release, dependencies, labels, a result with evidence. They are steps, not features.
- **When Linear is connected:**
  - **Reads are automatic:** any ticket identifier (`ENG-1234`) in a message, thread title, branch or PR title is linked and previewed.
  - **Writes are deliberate only:** create an issue from a thread, create a channel for an issue, move status at a milestone, or post a summary comment.
    Each is an explicit action by a person or agent, recorded as `external.action_*` events.
  - Hub activity is **never** mirrored to Linear automatically. The hub never moves status itself; Linear's own GitHub integration does that.
  - One Linear issue can link to many hub tasks. Linear teams can be imported as hub teams (ADR-0017).
- **Without Linear**, hub tasks stand on their own, and ticket-like text is plain text.

## Consequences
- Linear stays clean and meaningful.
- The hub doesn't grow into a full tracker. A board view for humans is out of scope for now.

## Amendment 1 (2026-12-05): hub tasks are parked

**Owner's decision.** Hub tasks (#174, #181) were built as the steps of a swarm, and later proposed as the work
queue (#298). Neither use happened:
- **Swarms** give every sub-agent its own thread with a brief (`hub swarm add`), and that brief *is* the step.
- **The queue** stays a GitHub issue (#227). Moving it to tasks solved nothing it named: status in more places, not
  fewer; no wake on reorder; one lead, so claims never collide.

The real hub had **no tasks** when this was decided.

- **Tasks are parked:** no new work on them until a real need appears (ADR-0022). The merged code (claims, leases,
  dependencies, order and hold, `hub tasks import-github`) stays as it is and keeps its tests. #298, #329, #330 and #373
  are closed as not planned.
- **"Something needs doing" has one place per case:** a **swarm brief** (steps for sub-agents), a **handoff** (asking
  an agent to take work), an **ask** (a question for a person), and the **thread brief's open points** (#302, shown in
  the thread panel #364) for what people see as still open. A future need for claims and leases on open points can
  build on tasks; that is a new decision.
- **The daemon's sub-agent prompt** no longer tells every sub-agent to claim tasks: only a brief that names tasks does.
- The web keeps its read-only task list per channel. It isn't developed further.

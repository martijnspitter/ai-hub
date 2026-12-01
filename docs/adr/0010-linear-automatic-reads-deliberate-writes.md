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

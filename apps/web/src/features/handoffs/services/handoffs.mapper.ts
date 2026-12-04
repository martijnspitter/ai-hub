import type { HandoffAgent, HandoffDraft, HandoffRequest } from "../types/handoffs.types";

/** The hub's limit on what a handoff says. */
export const maxWhat = 2000;
/** The hub's limit on a handoff's repo. */
export const maxRepo = 200;

/** The draft that closes the form and forgets what was typed. */
export const closedDraft: HandoffDraft = { open: false, agent: "", what: "", repo: "" };

/**
 * The agents a handoff can ask: personal agents of other people (the hub refuses your own agent, and an agent without
 * an owner has nobody to accept), by name.
 */
export function askableAgents(
	agents: readonly HandoffAgent[],
	me: { readonly userId: string; readonly agentId: string } | null,
): readonly HandoffAgent[] {
	return agents
		.filter(
			(agent) =>
				agent.owner !== null && agent.agentId !== me?.agentId && agent.owner.id !== me?.userId,
		)
		.toSorted((a, b) => a.name.localeCompare(b.name));
}

/** The form's values: what was typed, else empty. */
export function handoffForm(draft: HandoffDraft | null) {
	return {
		open: draft?.open ?? false,
		agent: draft?.agent ?? "",
		what: draft?.what ?? "",
		repo: draft?.repo ?? "",
	};
}

/** Whether the draft can be sent: an agent is picked and the work is said within the hub's limits. */
export function canRequest(draft: HandoffDraft | null): boolean {
	const form = handoffForm(draft);
	const what = form.what.trim();
	return (
		form.agent !== "" &&
		what !== "" &&
		[...what].length <= maxWhat &&
		[...form.repo.trim()].length <= maxRepo
	);
}

/** The handoff to send for the draft in a thread (any message of it). */
export function handoffRequest(threadId: string, draft: HandoffDraft | null): HandoffRequest {
	const form = handoffForm(draft);
	return {
		agent: form.agent,
		threadId,
		what: form.what.trim(),
		repo: form.repo.trim(),
	};
}

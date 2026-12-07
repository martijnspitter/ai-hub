import type { CommandViewData, CommandViewItem } from "@/core/actions/command-view";
import { paths } from "@/shared/lib/paths";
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

/** The agent a handoff form names, as its profile says it (the form shows it as fixed text); the handle alone while unread. */
export function pickedAgent(
	agents: readonly HandoffAgent[] | null,
	handle: string,
): { readonly handle: string; readonly name: string } | null {
	if (handle === "") {
		return null;
	}
	const found = agents?.find((agent) => agent.handle === handle);
	return { handle, name: found?.name ?? handle };
}

/** The second line of an agent's row: its expertise, else what its profile says, else the repos it works in. */
export function expertiseHint(agent: HandoffAgent): string {
	return agent.expertise.trim() || agent.description.trim() || agent.repos.join(", ");
}

/**
 * The items of the `handoff.agent` view of the command centre: the agents a handoff can ask (other people's, never your
 * own, never one without an owner; see `askableAgents`), hint = expertise. `↵` opens the handoff form for `threadId`
 * with the agent set; `⌘K` offers the agent's profile.
 */
export function toHandoffAgentViewData(input: {
	readonly agents: readonly HandoffAgent[] | null;
	readonly me: { readonly userId: string; readonly agentId: string } | null;
	readonly threadId: string;
	readonly state: "loading" | "ready" | "failed";
}): CommandViewData {
	const { agents, me, threadId, state } = input;
	if (!agents) {
		return { state: state === "ready" ? "loading" : state, items: [] };
	}
	const items = askableAgents(agents, me).map(
		(agent): CommandViewItem => ({
			id: agent.handle,
			label: agent.name,
			hint: expertiseHint(agent),
			actions: {
				primary: {
					actionId: "handoff.compose",
					data: { agent: agent.handle, threadId },
					label: "actions.handoff.compose",
				},
				more: [
					{
						actionId: "nav.open",
						data: { path: paths.agentProfile(agent.agentId) },
						label: "actions.conversation.openProfile",
					},
				],
			},
			detail: {
				owner: agent.owner?.name ?? "",
				expertise: agent.expertise,
				description: agent.description,
				tags: agent.tags.join(", "),
				repos: agent.repos.join(", "),
			},
		}),
	);
	return { state: "ready", items };
}

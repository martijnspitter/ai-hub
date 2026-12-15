import { translate } from "@/core/i18n/translate";
import type { Invocation } from "../types/extensions.types";

/** How many of a thread's invocations the thread shows: the newest, so a long thread doesn't gather a list. */
const MAX_LINES = 3;

/** One invocation as a line under the thread's messages, like the activity line. */
export interface InvocationLineViewModel {
	readonly id: string;
	readonly state: Exclude<Invocation["state"], "done"> | "waiting";
	readonly text: string;
	/** After the sentence: the daemon's reason for a failure. */
	readonly note: string;
}

/**
 * The thread's invocations still worth a line (the newest, oldest first), in the words of the person looking: their agent, or
 * just an agent. A done one has no line: its answer is the agent's reply in the thread, so the line would only linger.
 * Queued, waiting, running and failed ones stay (a failure keeps its reason). A command that declares an output (ADR-0038
 * amendment 2) has no line: its run is the result card's frame (`command-runs`).
 */
export function toInvocationLines(
	invocations: readonly Invocation[],
	threadId: string,
	myUserId: string | null,
): InvocationLineViewModel[] {
	return invocations
		.filter(
			(invocation): invocation is Invocation & { state: Exclude<Invocation["state"], "done"> } =>
				invocation.threadId === threadId &&
				invocation.state !== "done" &&
				invocation.output === null,
		)
		.slice(-MAX_LINES)
		.map((invocation) => {
			const command = `/${invocation.commandId}`;
			const agent = translate(
				invocation.userId === myUserId ? "extensions.agent.mine" : "extensions.agent.other",
			);
			const waiting = invocation.state === "queued" && invocation.runnerOffline;
			const key = waiting ? "waiting" : invocation.state;
			return {
				id: invocation.id,
				state: waiting ? "waiting" : invocation.state,
				text: translate(`extensions.invocation.${key}`, { command, agent }),
				note: invocation.state === "failed" ? invocation.reason : "",
			};
		});
}

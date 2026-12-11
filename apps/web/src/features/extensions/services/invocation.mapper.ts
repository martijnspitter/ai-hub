import { translate } from "@/core/i18n/translate";
import type { Invocation } from "../types/extensions.types";

/** How many of a thread's invocations the thread shows: the newest, so a long thread doesn't gather a list. */
const MAX_LINES = 3;

/** One invocation as a line under the thread's messages, like the activity line. */
export interface InvocationLineViewModel {
	readonly id: string;
	readonly state: Invocation["state"] | "waiting";
	readonly text: string;
	/** After the sentence: the daemon's reason for a failure, or where the answer is. */
	readonly note: string;
}

/** The newest invocations in a thread, oldest first, in the words of the person looking: their agent, or just an agent. */
export function toInvocationLines(
	invocations: readonly Invocation[],
	threadId: string,
	myUserId: string | null,
): InvocationLineViewModel[] {
	return invocations
		.filter((invocation) => invocation.threadId === threadId)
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
				note:
					invocation.state === "failed"
						? invocation.reason
						: invocation.state === "done"
							? translate("extensions.invocation.doneNote")
							: "",
			};
		});
}

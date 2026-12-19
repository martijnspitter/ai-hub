import type { Settler } from "@/core/middleware/settle.middleware";
import { agentHandlesOf } from "../services/addressed.mapper";
import { addressedOpened } from "./addressed.slice";

/**
 * Opening a conversation through an agent's handle (the "message" action of `anna/agent`, `create_direct_conversation`)
 * lands in the conversation of its owner, so the composer there is told who the messages are for (#833).
 */
const settleOpened: Settler = (command, result) => {
	const handles = agentHandlesOf((command.payload as { handles: readonly string[] }).handles);
	return result.ok && handles.length > 0
		? addressedOpened({ conversationId: result.value as string, handles })
		: null;
};

/** The commands that open a conversation, by type: the feature's settlers. */
export const addressedSettlers: Readonly<Record<string, Settler>> = {
	create_direct_conversation: settleOpened,
};

import type { ThreadMoves } from "../types/thread.types";
import { useThreadActions } from "../use-cases/use-thread-actions.use-case";

/** Publishes what the open thread's actions need and reads the thread as it is looked at. Renders nothing. */
export function ThreadActionsView({
	threadId,
	closePath,
	listScope,
	moves,
	state,
}: {
	threadId: string;
	closePath: string;
	listScope: string;
	moves: ThreadMoves;
	state: string;
}) {
	useThreadActions(threadId, closePath, listScope, moves, state);
	return null;
}

import type { ThreadMoves } from "../types/thread.types";
import { useThreadActions } from "../use-cases/use-thread-actions.use-case";

/** Publishes what the open thread's actions need. Renders nothing. */
export function ThreadActionsView({
	closePath,
	listScope,
	moves,
}: {
	closePath: string;
	listScope: string;
	moves: ThreadMoves;
}) {
	useThreadActions(closePath, listScope, moves);
	return null;
}

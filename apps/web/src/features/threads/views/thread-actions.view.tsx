import type { ThreadMoves } from "../types/thread.types";
import { useThreadActions } from "../use-cases/use-thread-actions.use-case";

/** Publishes what the open thread's actions need and reads the thread as it is looked at. Renders nothing. */
export function ThreadActionsView({
	threadId,
	closePath,
	panelPath,
	panelWide,
	listScope,
	moves,
	state,
	notify,
	inChannel,
}: {
	threadId: string;
	closePath: string;
	panelPath: string;
	panelWide: boolean;
	listScope: string;
	moves: ThreadMoves;
	state: string;
	notify: string;
	inChannel: boolean;
}) {
	useThreadActions(
		threadId,
		closePath,
		panelPath,
		panelWide,
		listScope,
		moves,
		state,
		notify,
		inChannel,
	);
	return null;
}

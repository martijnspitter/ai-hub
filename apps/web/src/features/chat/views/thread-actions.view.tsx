import { useThreadActions } from "../use-cases/use-thread-actions.use-case";

/** Publishes what the open thread's actions need. Renders nothing. */
export function ThreadActionsView({
	closePath,
	listScope,
}: {
	closePath: string;
	listScope: string;
}) {
	useThreadActions(closePath, listScope);
	return null;
}

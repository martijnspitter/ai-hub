import type { SpaceLink } from "../types/chat.types";
import type { ThreadMoves } from "../types/thread.types";
import { spacePath } from "./space-link.mapper";

/** The thread list's order (latest activity first): `j` is the next one down, `k` the one above. */
export function toThreadMoves(
	link: SpaceLink,
	threadIds: readonly string[],
	openId: string,
): ThreadMoves {
	const index = threadIds.indexOf(openId);
	const pathAt = (at: number | undefined) => {
		const id = at === undefined ? undefined : threadIds[at];
		return id === undefined ? "" : spacePath(link, id);
	};
	const first = threadIds.length > 0 && index !== 0 ? 0 : undefined;
	const last =
		threadIds.length > 0 && index !== threadIds.length - 1 ? threadIds.length - 1 : undefined;
	return {
		previousPath: index > 0 ? pathAt(index - 1) : "",
		nextPath: index >= 0 ? pathAt(index + 1) : "",
		firstPath: pathAt(first),
		lastPath: pathAt(last),
	};
}

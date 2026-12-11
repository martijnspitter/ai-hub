import type { Settler } from "@/core/middleware/settle.middleware";
import { starSet, starsSeeded } from "./stars.slice";

/** A star the hub refused was shown at once: take it back. (An accepted one is settled by `space.star_set`.) */
const settleStar: Settler = (command, result) => {
	const { spaceId, starred } = command.payload as { spaceId: string; starred: boolean };
	return result.ok ? null : starSet({ spaceId, starred: !starred });
};

/**
 * `list_direct_conversations` also says which conversations you starred (#663): its result seeds the stars. Read by
 * shape, so this feature needs nothing from chat.
 */
const seedFromConversations: Settler = (_command, result) =>
	result.ok
		? starsSeeded(
				(result.value as readonly { conversation: { id: string }; starred: boolean }[]).map(
					({ conversation, starred }) => ({ spaceId: conversation.id, starred }),
				),
			)
		: null;

/** The commands that move stars, by type: pass to `createSettleMiddleware`. */
export const starSettlers: Readonly<Record<string, Settler>> = {
	set_channel_star: settleStar,
	set_direct_conversation_star: settleStar,
	list_direct_conversations: seedFromConversations,
};

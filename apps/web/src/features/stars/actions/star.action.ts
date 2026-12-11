import { defineAction } from "@/core/actions/action";
import { SetChannelStarCommand } from "../commands/set-channel-star.command";
import { SetDirectConversationStarCommand } from "../commands/set-direct-conversation-star.command";

/**
 * Star or unstar a space (#654, #663): the context says the space, whether it is a `channel` or a `direct`
 * conversation, and whether it is `starred` now. The star is the hub's; the sidebar's rows and a chat's header run it.
 */
export const starActions = [
	defineAction({
		id: "sidebar.toggleStar",
		group: "navigation",
		label: "actions.sidebar.toggleStar",
		where: "global",
		command: ({ data }) => {
			if (!data.spaceId) return null;
			const star = { spaceId: data.spaceId, starred: data.starred !== "true" };
			return data.spaceKind === "direct"
				? SetDirectConversationStarCommand(star)
				: SetChannelStarCommand(star);
		},
	}),
];

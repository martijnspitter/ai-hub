import type { SidebarRow } from "@/core/actions/use-sidebar-selection";
import type { ThreadSummary } from "@/features/channels";
import { paths } from "@/shared/lib/paths";

/** A space as the sidebar draws its row. */
export interface SidebarSpace {
	readonly spaceId: string;
	/** A channel's name as routes carry it; empty for a direct conversation. */
	readonly name: string;
	readonly notifyMode: string;
	readonly unfolded: boolean;
}

/**
 * The rows the sidebar's keyboard moves through (`j`/`k`), in the order shown (#553): the direct conversations, then each
 * channel followed by its threads while it is unfolded. A folded section has no rows. A channel row's own actions
 * (`→`/`←` and the channel's menu) apply to it through the `channel` context.
 */
export function toSidebarRows(
	direct: readonly SidebarSpace[],
	channels: readonly SidebarSpace[],
	threads: Readonly<Record<string, readonly ThreadSummary[]>>,
	folded: readonly string[],
): SidebarRow[] {
	return [
		...(folded.includes("direct")
			? []
			: direct.map((space) => ({
					id: space.spaceId,
					openPath: paths.conversation(space.spaceId),
				}))),
		...(folded.includes("channels")
			? []
			: channels.flatMap((channel) => [
					{
						id: channel.spaceId,
						openPath: paths.channel(channel.name),
						itemContexts: ["channel"],
						itemData: { channelId: channel.spaceId, channelNotify: channel.notifyMode },
					},
					...(channel.unfolded ? (threads[channel.spaceId] ?? []) : []).map((thread) => ({
						id: thread.id,
						openPath: paths.channelThread(channel.name, thread.id),
					})),
				])),
	];
}

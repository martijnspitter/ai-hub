import type { SidebarRow } from "@/core/actions/use-sidebar-selection";
import type { ThreadSummary } from "@/features/channels";
import { paths } from "@/shared/lib/paths";

/** A space as the sidebar draws its row. */
export interface SidebarSpace {
	readonly spaceId: string;
	/** The row's id in the selection and its fold key: the space id, or `starred:<spaceId>` on a Starred copy (#682). */
	readonly rowKey: string;
	/** What the ids of its threads start with: empty, or `starred:` on a Starred copy. */
	readonly rowPrefix: string;
	/** A channel's name as routes carry it; empty for a direct conversation. */
	readonly name: string;
	readonly notifyMode: string;
	readonly unfolded: boolean;
}

const rowsOf = (
	spaces: readonly SidebarSpace[],
	threads: Readonly<Record<string, readonly ThreadSummary[]>>,
): SidebarRow[] =>
	spaces.flatMap((space) =>
		space.name === ""
			? [{ id: space.rowKey, openPath: paths.conversation(space.spaceId) }]
			: [
					{
						id: space.rowKey,
						openPath: paths.channel(space.name),
						itemContexts: ["channel"],
						itemData: {
							channelId: space.spaceId,
							foldKey: space.rowKey,
							channelNotify: space.notifyMode,
						},
					},
					...(space.unfolded ? (threads[space.spaceId] ?? []) : []).map((thread) => ({
						id: `${space.rowPrefix}${thread.id}`,
						openPath: paths.channelThread(space.name, thread.id),
					})),
				],
	);

/**
 * The rows the sidebar's keyboard moves through (`j`/`k`), in the order shown (#553, #655): the starred spaces, the
 * direct conversations, then each channel followed by its threads while it is unfolded (a starred channel too, in
 * Starred and in Channels: two rows with their own ids and folds, #682). A folded section has no rows. A channel row's own actions (`→`/`←` and the channel's menu) apply to it
 * through the `channel` context.
 */
export function toSidebarRows(
	sections: {
		readonly starred: readonly SidebarSpace[];
		readonly direct: readonly SidebarSpace[];
		readonly channels: readonly SidebarSpace[];
	},
	threads: Readonly<Record<string, readonly ThreadSummary[]>>,
	folded: readonly string[],
): SidebarRow[] {
	return (["starred", "direct", "channels"] as const).flatMap((section) =>
		folded.includes(section) ? [] : rowsOf(sections[section], threads),
	);
}

import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActivityServiceToken, useWorkingThreadsRepository } from "@/features/activity";
import { ChannelsServiceToken } from "@/features/channels";
import { useInboxRepository, useUnreadThreadsRepository } from "@/features/inbox";
import {
	useChannelThreadsLoadedRepository,
	useHasUnknownListedThreadRepository,
	useShownThreadsRepository,
} from "../repositories/use-channel-threads.repository";
import { threadsNeedingYou, toChannelThreadRow } from "../services/channel-threads.mapper";
import type { ChannelThreadsViewModel } from "../types/channel-threads.types";

export interface ChannelThreadsTarget {
	/** The channel's id (`spc_…`). */
	readonly spaceId: string;
	/** The row's own id and fold key (#682): `spaceId`, or `starred:<spaceId>` on the Starred copy. */
	readonly rowKey: string;
	/** What the ids of its thread rows start with: empty, or `starred:`. */
	readonly rowPrefix: string;
	/** Its name as routes carry it (`dev`). */
	readonly name: string;
	/** Its display name, `#dev`. */
	readonly label: string;
	/** Your own setting for it (`normal`, `muted`, `following`). */
	readonly notifyMode: string;
}

/**
 * The threads under a channel of the sidebar (#553, docs/design/05 §6): at most five, nested like the swarms under My
 * agent. It reads them only while the channel is unfolded, and keeps them live through the event stream: the threads
 * of your unit first (newest activity of you or your agent), else the most active ones. Unread, mute and follow
 * come from the inbox as for a channel, the working mark from the activity feature.
 */
export function useChannelThreads(channel: ChannelThreadsTarget): {
	readonly viewModel: ChannelThreadsViewModel;
} {
	const channels = useInjected(ChannelsServiceToken);
	const activity = useInjected(ActivityServiceToken);
	const prefs = useUiPrefsRepository();
	const loaded = useChannelThreadsLoadedRepository(channel.spaceId);
	const unknown = useHasUnknownListedThreadRepository(channel.spaceId);
	const threads = useShownThreadsRepository()[channel.spaceId];
	const unread = useUnreadThreadsRepository();
	const { items } = useInboxRepository();
	const working = useWorkingThreadsRepository();
	const unfolded = prefs.unfolded.includes(channel.rowKey);

	useEffect(() => {
		if (unfolded) {
			void channels.loadSidebarThreads(channel.spaceId);
		}
	}, [channels, channel.spaceId, unfolded]);
	// A reply of yours in a thread that was never loaded: read the list again to bring it.
	useEffect(() => {
		if (unfolded && unknown) {
			void channels.loadSidebarThreads(channel.spaceId);
		}
	}, [channels, channel.spaceId, unfolded, unknown]);
	// The working mark: what agents are doing in the shown threads (the stream keeps it current after).
	const ids = (threads ?? []).map((thread) => thread.id).join(",");
	useEffect(() => {
		for (const id of ids === "" ? [] : ids.split(",")) {
			void activity.loadActivity(id);
		}
	}, [activity, ids]);

	const marks = {
		unread,
		needsYou: threadsNeedingYou(items.map((record) => record.item)),
		working,
		channelNotify: channel.notifyMode,
	};
	return {
		viewModel: {
			state: !unfolded ? "folded" : loaded ? "ready" : "loading",
			rows: (threads ?? []).map((thread) => toChannelThreadRow(thread, marks)),
			moreLabel: translate("channelThreads.more", { channel: channel.label }),
			listLabel: translate("channelThreads.list", { channel: channel.label }),
		},
	};
}

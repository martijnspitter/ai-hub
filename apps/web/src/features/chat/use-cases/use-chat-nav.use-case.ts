import { useParams } from "@tanstack/react-router";
import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useUiPrefsRepository } from "@/core/repositories/use-ui-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { UiPrefsServiceToken } from "@/core/services/ui-prefs.service";
import { starredRowPrefix } from "@/core/types/ui-prefs.types";
import { useSidebarRows } from "@/features/channel-threads";
import type { NotifyMode } from "@/features/channels";
import { useSpacesNeedingYouRepository, useUnreadRepository } from "@/features/inbox";
import { type NotifyViewModel, toNotifyViewModel } from "@/features/notifications";
import { useMoveLocalStars, useStarredRepository } from "@/features/stars";
import { useChatChannelsRepository } from "../repositories/use-chat-channels.repository";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useConversationsRepository } from "../repositories/use-conversations.repository";
import { ChatServiceToken } from "../services/chat.service";
import { conversationLabel } from "../services/conversation-label.mapper";
import { directNavEntries, starredNavEntries, unreadMarker } from "../services/nav-entries.mapper";

export interface NavEntryViewModel {
	/** The space id (`spc_…`). */
	readonly spaceId: string;
	/**
	 * The row's own id: the keyboard selection, the React key and the fold of its threads (`UiPrefs.unfolded`). A starred
	 * space is in two sections (#682): its Starred copy is `starred:<spaceId>`, so one row never selects or unfolds the other.
	 */
	readonly rowKey: string;
	/** What the row's key and its threads' ids start with: empty, or `starred:` on the Starred copy. */
	readonly rowPrefix: string;
	readonly label: string;
	/** Open inbox items in it; 0 hides the marker. */
	readonly unread: number;
	/** A muted channel has no count: a dot says a mention or ask is waiting (#295). */
	readonly dot: boolean;
	/** "Muted" or "Following" next to the label; null while normal. */
	readonly notifyMark: string | null;
	readonly starred: boolean;
	/** "Star #dev" / "Unstar #dev": what the star button says. */
	readonly starLabel: string;
	/** The channel's mute and follow menu (#295); null for a direct conversation. */
	readonly notify: NotifyViewModel | null;
	/** The channel's setting, carried to its actions. */
	readonly notifyMode: string;
	/** A channel's name as routes carry it (`dev`); empty for a direct conversation. */
	readonly name: string;
	/** Whether the channel shows its threads under it (#553); always false for a direct conversation. */
	readonly unfolded: boolean;
}

/**
 * The sidebar holds your conversations (docs/design/05 §6, #282): the starred ones in a section of their own on top (#655: a
 * shortcut, they stay in their own section too, #682), the 10 most recent direct conversations (older unread ones too) and every channel you are a member of. "New" and "+" open the
 * pickers. Stars are the hub's, folds are kept per browser. Opening one only navigates: items clear when their thread is opened
 * (#238) or by hand. A channel unfolds into its last threads (#553, `features/channel-threads`); `j`/`k` move through
 * the rows, those threads included, while one has focus.
 */
export function useChatNav() {
	const service = useInjected(ChatServiceToken);
	const sidebar = useInjected(UiPrefsServiceToken);
	const actions = useInjected(ActionServiceToken);
	const me = useChatMeRepository();
	const { conversations, self, actors, loaded } = useConversationsRepository();
	const channels = useChatChannelsRepository();
	const unread = useUnreadRepository();
	const needsYou = useSpacesNeedingYouRepository();
	const prefs = useUiPrefsRepository();
	const starredIds = useStarredRepository();
	const { conversationId } = useParams({ strict: false });

	useEffect(() => {
		void service.loadChannels();
		void sidebar.loadPrefs();
	}, [service, sidebar]);
	// A conversation an event announced names actors by id only: the list brings their profiles.
	const unknown = conversations
		.flatMap((conversation) => conversation.participantIds)
		.filter((id) => !actors[id])
		.join(",");
	useEffect(() => {
		if (!loaded || unknown !== "") {
			void service.loadConversations();
		}
	}, [service, loaded, unknown]);

	const count = (spaceId: string | undefined) => (spaceId ? (unread[spaceId]?.length ?? 0) : 0);
	const entry = (
		spaceId: string,
		label: string,
		notify: NotifyMode | null = null,
		name = "",
	): NavEntryViewModel => {
		const unfolded = name !== "" && prefs.unfolded.includes(spaceId);
		const starred = starredIds.includes(spaceId);
		const marker = unreadMarker(count(spaceId), notify === "muted", needsYou[spaceId] === true);
		return {
			spaceId,
			rowKey: spaceId,
			rowPrefix: "",
			label,
			unread: marker.count,
			dot: marker.dot,
			notifyMark:
				notify === "muted"
					? translate("chat.muted")
					: notify === "following"
						? translate("chat.following")
						: null,
			starred,
			starLabel: translate(starred ? "nav.unstar" : "nav.star", { name: label }),
			notify: notify === null ? null : toNotifyViewModel(notify, label, null),
			notifyMode: notify ?? "normal",
			name,
			unfolded,
		};
	};
	const direct = conversations
		.filter((conversation) => conversation.id !== self?.id)
		.map((conversation) => entry(conversation.id, conversationLabel(conversation, actors, me)));
	const channelEntries = channels
		.filter((channel) => channel.isMember)
		.map((channel) => ({
			...entry(
				channel.id,
				translate("channels.name", { name: channel.name }),
				channel.notify ?? "normal",
				channel.name,
			),
		}));
	useMoveLocalStars(conversations.map(({ id }) => id));
	const starredEntries = starredNavEntries(channelEntries, direct, starredIds).map(
		(space): NavEntryViewModel => {
			const rowKey = `${starredRowPrefix}${space.spaceId}`;
			return {
				...space,
				rowKey,
				rowPrefix: starredRowPrefix,
				unfolded: space.name !== "" && prefs.unfolded.includes(rowKey),
			};
		},
	);
	const directEntries = directNavEntries(direct, conversationId ?? null);
	const channelRows = channelEntries;
	const { selectedId, handlers: rows } = useSidebarRows({
		starred: starredEntries,
		direct: directEntries,
		channels: channelRows,
	});
	return {
		viewModel: {
			selectedId,
			starred: {
				entries: starredEntries,
				folded: prefs.folded.includes("starred"),
			},
			direct: {
				entries: directEntries,
				folded: prefs.folded.includes("direct"),
			},
			channels: {
				entries: channelRows,
				folded: prefs.folded.includes("channels"),
			},
		},
		handlers: {
			onToggleStar: (spaceId: string) =>
				void actions.runById(
					"sidebar.toggleStar",
					contextOf({
						spaceId,
						spaceKind: channels.some((channel) => channel.id === spaceId) ? "channel" : "direct",
						starred: String(starredIds.includes(spaceId)),
					}),
				),
			onToggleMute: (spaceId: string, notify: string) =>
				void actions.runById(
					"channel.toggleMute",
					contextOf({ channelId: spaceId, channelNotify: notify }),
				),
			onToggleFollow: (spaceId: string, notify: string) =>
				void actions.runById(
					"channel.toggleFollow",
					contextOf({ channelId: spaceId, channelNotify: notify }),
				),
			onNewConversation: () => void actions.runById("conversation.new", contextOf({})),
			onBrowseChannels: () => void actions.runById("channel.browse", contextOf({})),
			...rows,
			onToggleSection: (section: string) =>
				void actions.runById("sidebar.toggleSection", contextOf({ section })),
		},
	};
}

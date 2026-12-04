import { useParams } from "@tanstack/react-router";
import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { useSidebarPrefsRepository } from "@/core/repositories/use-sidebar-prefs.repository";
import { ActionServiceToken } from "@/core/services/action.service";
import { SidebarServiceToken } from "@/core/services/sidebar.service";
import { useUnreadRepository } from "@/features/inbox";
import { useChatChannelsRepository } from "../repositories/use-chat-channels.repository";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useConversationsRepository } from "../repositories/use-conversations.repository";
import { ChatServiceToken } from "../services/chat.service";
import { conversationLabel } from "../services/conversation-label.mapper";
import { visibleNavEntries } from "../services/nav-entries.mapper";

export interface NavEntryViewModel {
	/** The space id (`spc_…`). */
	readonly spaceId: string;
	readonly label: string;
	/** Open inbox items in it; 0 hides the marker. */
	readonly unread: number;
	readonly starred: boolean;
	/** "Star #dev" / "Unstar #dev": what the star button says. */
	readonly starLabel: string;
}

/**
 * The sidebar's conversations (docs/design/05, variant A with C's rule): your direct conversations and the channels,
 * each showing only what is starred or unread (and the open one), with the rest behind "All …". Stars and folds are
 * kept per browser. Opening one only navigates: items clear when their thread is opened (#238) or by hand.
 */
export function useChatNav() {
	const service = useInjected(ChatServiceToken);
	const sidebar = useInjected(SidebarServiceToken);
	const actions = useInjected(ActionServiceToken);
	const me = useChatMeRepository();
	const { conversations, self, actors, loaded } = useConversationsRepository();
	const channels = useChatChannelsRepository();
	const unread = useUnreadRepository();
	const prefs = useSidebarPrefsRepository();
	const { channel: openChannel, conversationId } = useParams({ strict: false });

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
	const entry = (spaceId: string, label: string): NavEntryViewModel => {
		const starred = prefs.starred.includes(spaceId);
		return {
			spaceId,
			label,
			unread: count(spaceId),
			starred,
			starLabel: translate(starred ? "nav.unstar" : "nav.star", { name: label }),
		};
	};
	const direct = conversations
		.filter((conversation) => conversation.id !== self?.id)
		.map((conversation) => entry(conversation.id, conversationLabel(conversation, actors, me)));
	const channelEntries = channels.map((channel) => ({
		...entry(channel.id, translate("channels.name", { name: channel.name })),
		name: channel.name,
	}));
	const openChannelId = channels.find((channel) => channel.name === openChannel)?.id ?? null;
	return {
		viewModel: {
			direct: {
				entries: visibleNavEntries(direct, prefs.starred, conversationId ?? null),
				total: direct.length,
				folded: prefs.folded.includes("direct"),
			},
			channels: {
				entries: visibleNavEntries(channelEntries, prefs.starred, openChannelId),
				total: channelEntries.length,
				folded: prefs.folded.includes("channels"),
			},
		},
		handlers: {
			onToggleStar: (spaceId: string) =>
				void actions.runById("sidebar.toggleStar", contextOf({ spaceId })),
			onToggleSection: (section: string) =>
				void actions.runById("sidebar.toggleSection", contextOf({ section })),
		},
	};
}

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
import { channelNavEntries, directNavEntries } from "../services/nav-entries.mapper";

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
 * The sidebar holds your conversations (docs/design/05 §6, #282): the 10 most recent direct conversations (older
 * unread ones too) and every channel you are a member of, starred ones pinned first in each. "New" and "+" open the
 * pickers. Stars and folds are kept per browser. Opening one only navigates: items clear when their thread is opened
 * (#238) or by hand.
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
	const channelEntries = channels
		.filter((channel) => channel.isMember)
		.map((channel) => ({
			...entry(channel.id, translate("channels.name", { name: channel.name })),
			name: channel.name,
		}));
	return {
		viewModel: {
			direct: {
				entries: directNavEntries(direct, prefs.starred, conversationId ?? null),
				folded: prefs.folded.includes("direct"),
			},
			channels: {
				entries: channelNavEntries(channelEntries, prefs.starred),
				folded: prefs.folded.includes("channels"),
			},
		},
		handlers: {
			onToggleStar: (spaceId: string) =>
				void actions.runById("sidebar.toggleStar", contextOf({ spaceId })),
			onOpenDirectPicker: () => void actions.runById("picker.direct", contextOf({})),
			onOpenChannelsPicker: () => void actions.runById("picker.channels", contextOf({})),
			onToggleSection: (section: string) =>
				void actions.runById("sidebar.toggleSection", contextOf({ section })),
		},
	};
}

import { useEffect } from "react";
import { contextOf } from "@/core/actions/action";
import { useInjected } from "@/core/di/use-injected";
import { translate } from "@/core/i18n/translate";
import { ActionServiceToken } from "@/core/services/action.service";
import { useUnreadRepository } from "@/features/inbox";
import { useChatChannelsRepository } from "../repositories/use-chat-channels.repository";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useConversationsRepository } from "../repositories/use-conversations.repository";
import { ChatServiceToken } from "../services/chat.service";
import { conversationLabel } from "../services/conversation-label.mapper";

export interface NavEntryViewModel {
	/** The space id (`spc_…`); empty for the conversation with your agent before it exists. */
	readonly spaceId: string;
	readonly label: string;
	/** Open inbox items in it; 0 hides the marker. */
	readonly unread: number;
}

/**
 * The sidebar: the conversation with your own agent first, your other direct conversations (latest activity first),
 * then the channels, with unread markers from the inbox. Opening one marks its inbox items done.
 */
export function useChatNav() {
	const service = useInjected(ChatServiceToken);
	const actions = useInjected(ActionServiceToken);
	const me = useChatMeRepository();
	const { conversations, self, actors, loaded } = useConversationsRepository();
	const channels = useChatChannelsRepository();
	const unread = useUnreadRepository();

	useEffect(() => {
		void service.loadChannels();
	}, [service]);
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
	return {
		viewModel: {
			self: {
				spaceId: self?.id ?? "",
				label: me?.agent.display_name ?? translate("nav.me"),
				unread: count(self?.id),
			} satisfies NavEntryViewModel,
			direct: conversations
				.filter((conversation) => conversation.id !== self?.id)
				.map(
					(conversation): NavEntryViewModel => ({
						spaceId: conversation.id,
						label: conversationLabel(conversation, actors, me),
						unread: count(conversation.id),
					}),
				),
			channels: channels.map((channel) => ({
				spaceId: channel.id,
				name: channel.name,
				label: translate("channels.name", { name: channel.name }),
				unread: count(channel.id),
			})),
		},
		handlers: {
			onOpen: (spaceId: string) => {
				for (const itemId of spaceId ? (unread[spaceId] ?? []) : []) {
					void actions.runById("inbox.done", contextOf({ itemId }));
				}
			},
		},
	};
}

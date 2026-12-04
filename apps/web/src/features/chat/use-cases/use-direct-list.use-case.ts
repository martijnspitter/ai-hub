import { translate } from "@/core/i18n/translate";
import { useUnreadRepository } from "@/features/inbox";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useConversationsRepository } from "../repositories/use-conversations.repository";
import { conversationLabel } from "../services/conversation-label.mapper";

/** Every direct conversation of yours but the one with your own agent, latest activity first: what "All direct" opens. */
export function useDirectList() {
	const me = useChatMeRepository();
	const { conversations, self, actors } = useConversationsRepository();
	const unread = useUnreadRepository();
	return {
		viewModel: {
			conversations: conversations
				.filter((conversation) => conversation.id !== self?.id)
				.map((conversation) => ({
					id: conversation.id,
					label: conversationLabel(conversation, actors, me),
					unread: unread[conversation.id]?.length ?? 0,
				})),
			title: translate("chat.direct.all"),
		},
	};
}

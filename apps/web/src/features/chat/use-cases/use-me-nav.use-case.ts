import { translate } from "@/core/i18n/translate";
import { useUnreadRepository } from "@/features/inbox";
import { useChatMeRepository } from "../repositories/use-chat-me.repository";
import { useConversationsRepository } from "../repositories/use-conversations.repository";

/** The sidebar's entry for the conversation with your own agent ("Me & my agent"), with its unread marker. */
export function useMeNav() {
	const me = useChatMeRepository();
	const { self } = useConversationsRepository();
	const unread = useUnreadRepository();
	return {
		viewModel: {
			label: me?.agent.display_name ?? translate("nav.me"),
			unread: self ? (unread[self.id]?.length ?? 0) : 0,
		},
	};
}

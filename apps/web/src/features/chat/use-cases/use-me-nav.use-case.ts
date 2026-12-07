import { translate } from "@/core/i18n/translate";
import { useUnreadRepository } from "@/features/inbox";
import {
	useConversationsRepository,
	useMyAgentNameRepository,
} from "../repositories/use-conversations.repository";

/** The sidebar's entry for the conversation with your own agent ("My agent"), with its unread marker. */
export function useMeNav() {
	const { self } = useConversationsRepository();
	const unread = useUnreadRepository();
	const agentName = useMyAgentNameRepository();
	return {
		viewModel: {
			label: translate("nav.me"),
			/** The name you gave your agent; the row stays "My agent" (#402). */
			subtitle: agentName,
			unread: self ? (unread[self.id]?.length ?? 0) : 0,
		},
	};
}

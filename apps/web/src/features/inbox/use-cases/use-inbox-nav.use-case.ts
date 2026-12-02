import { useEffect } from "react";
import { useInjected } from "@/core/di/use-injected";
import { useInboxCountRepository } from "../repositories/use-inbox-count.repository";
import { InboxServiceToken } from "../services/inbox.service";

/** The inbox entry in the sidebar, with how many items need you. Loads the inbox once, for the unread markers. */
export function useInboxNav() {
	const service = useInjected(InboxServiceToken);
	const count = useInboxCountRepository();
	useEffect(() => {
		void service.load();
	}, [service]);
	return { viewModel: { count, hasItems: count > 0 }, handlers: {} };
}

// Public surface of the inbox feature. Other features and the app shell import only from here.

export { inboxFeature } from "./inbox.feature";
export { useAskDetailsRepository } from "./repositories/use-ask-details.repository";
export { useInboxRepository } from "./repositories/use-inbox.repository";
export { useInboxCountRepository } from "./repositories/use-inbox-count.repository";
export { useSpacesNeedingYouRepository } from "./repositories/use-spaces-needing-you.repository";
export { useThreadTextAsksRepository } from "./repositories/use-thread-text-asks.repository";
export { useUnreadRepository } from "./repositories/use-unread.repository";
export { useUnreadThreadsRepository } from "./repositories/use-unread-threads.repository";
export {
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DISMISSED,
	INBOX_ITEM_DONE,
	isInboxItemEvent,
} from "./store/inbox-events";
export type {
	InboxItemKind,
	ThreadTextAsk,
} from "./types/inbox.types";
export { InboxView } from "./views/inbox.view";
export { InboxNavView } from "./views/inbox-nav.view";
export { ThreadLinkView } from "./views/thread-link.view";

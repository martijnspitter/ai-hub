// Public surface of the inbox feature. Other features and the app shell import only from here.
export { registerInboxFeature } from "./inbox.feature";
export { useInboxCountRepository } from "./repositories/use-inbox-count.repository";
export { useUnreadRepository } from "./repositories/use-unread.repository";
export { type IInboxService, InboxServiceToken } from "./services/inbox.service";
export { type InboxRootState, inboxReducer } from "./store/inbox.slice";
export {
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DISMISSED,
	INBOX_ITEM_DONE,
	inboxEventTypes,
} from "./store/inbox-events";
export type {
	InboxAsk,
	InboxItemChangedPayload,
	InboxItemCreatedPayload,
	InboxItemKind,
} from "./types/inbox.types";
export { InboxView } from "./views/inbox.view";
export { InboxNavView } from "./views/inbox-nav.view";

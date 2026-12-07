// Public surface of the inbox feature. Other features and the app shell import only from here.
export { askActions } from "./actions/ask.action";
export { inboxActions } from "./actions/inbox.action";
export { registerInboxFeature } from "./inbox.feature";
export { useAskConfirmationRepository } from "./repositories/use-ask-confirmation.repository";
export { useInboxCountRepository } from "./repositories/use-inbox-count.repository";
export { usePendingAnswersByAskRepository } from "./repositories/use-pending-answers.repository";
export { useSpacesNeedingYouRepository } from "./repositories/use-spaces-needing-you.repository";
export { useThreadTextAsksRepository } from "./repositories/use-thread-text-asks.repository";
export { useUnreadRepository } from "./repositories/use-unread.repository";
export { useUnreadThreadsRepository } from "./repositories/use-unread-threads.repository";
export { type IInboxService, InboxServiceToken } from "./services/inbox.service";
export {
	type AskConfirmationsRootState,
	askConfirmationsReducer,
} from "./store/ask-confirmations.slice";
export { type InboxRootState, inboxReducer } from "./store/inbox.slice";
export {
	INBOX_ITEM_CREATED,
	INBOX_ITEM_DISMISSED,
	INBOX_ITEM_DONE,
	inboxEventTypes,
} from "./store/inbox-events";
export {
	type PendingAnswersRootState,
	pendingAnswersReducer,
} from "./store/pending-answers.slice";
export type {
	AskConfirmation,
	InboxAsk,
	InboxItemChangedPayload,
	InboxItemCreatedPayload,
	InboxItemKind,
	ThreadTextAsk,
} from "./types/inbox.types";
export { InboxView } from "./views/inbox.view";
export { InboxNavView } from "./views/inbox-nav.view";
export { PendingAnswersView } from "./views/pending-answers.view";
export { ThreadLinkView } from "./views/thread-link.view";

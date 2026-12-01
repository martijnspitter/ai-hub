// Public surface of the inbox feature. Other features and the app shell import only from here.
export { registerInboxFeature } from "./inbox.feature";
export { useInboxCountRepository } from "./repositories/use-inbox-count.repository";
export { useUnreadRepository } from "./repositories/use-unread.repository";
export { type IInboxService, InboxServiceToken } from "./services/inbox.service";
export { inboxEventTypes } from "./store/inbox-events";
export { type InboxRootState, inboxReducer } from "./store/inbox.slice";
export { InboxView } from "./views/inbox.view";
export { InboxNavView } from "./views/inbox-nav.view";

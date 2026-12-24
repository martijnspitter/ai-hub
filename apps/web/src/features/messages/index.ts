// Public surface of the messages feature: showing a message and sending one. Other features import only from here.

export { messagesFeature } from "./messages.feature";
export { toAuthorViewModel } from "./services/author.mapper";
export {
	toMessageViewModel,
	toThreadMessageViewModels,
} from "./services/message.mapper";
export { messageFocusScope, messageReactScope } from "./services/message-scope.mapper";
export type {
	MessageViewModel,
	PendingMessageViewModel,
	ReactionHandlers,
} from "./types/message.types";
export { useApprovalCards } from "./use-cases/use-approval-cards.use-case";
export { usePendingSends } from "./use-cases/use-pending-sends.use-case";
export { MessageView } from "./views/message.view";
export { PendingMessageView } from "./views/pending-message.view";

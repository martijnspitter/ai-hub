// Public surface of the messages feature: showing a message and sending one. Other features import only from here.

export { messagesFeature } from "./messages.feature";
export { usePendingMessagesRepository } from "./repositories/use-pending-messages.repository";
export { toAuthorViewModel } from "./services/author.mapper";
export {
	toMessageViewModel,
	toPendingMessageViewModel,
	toThreadMessageViewModels,
} from "./services/message.mapper";
export { messageFocusScope, messageReactScope } from "./services/message-scope.mapper";
export type {
	MessageViewModel,
	PendingMessageViewModel,
	ReactionHandlers,
} from "./types/message.types";
export { MessageView } from "./views/message.view";
export { PendingMessageView } from "./views/pending-message.view";

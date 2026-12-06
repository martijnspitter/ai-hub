// Public surface of the chat feature: talking in direct conversations and channels. Other features and the app shell
// import only from here.
export { channelListActions } from "./actions/channel-list.action";
export { composerActions } from "./actions/composer.action";
export { messageActions } from "./actions/message.action";
export { threadActions } from "./actions/thread.action";
export { registerChatFeature } from "./chat.feature";
export { useChatMeRepository } from "./repositories/use-chat-me.repository";
export { useConversationsRepository } from "./repositories/use-conversations.repository";
export { conversationLabel } from "./services/conversation-label.mapper";
export { toThreadTitle } from "./services/thread-list.mapper";
export { chatEventTypes } from "./store/chat-events";
export { type ConversationsRootState, conversationsReducer } from "./store/conversations.slice";
export { type DraftsRootState, draftsReducer } from "./store/drafts.slice";
export {
	type HiddenThreadListsRootState,
	hiddenThreadListsReducer,
} from "./store/hidden-thread-lists.slice";
export { pendingMessageSettlers } from "./store/pending-message-settlers";
export {
	type PendingMessagesRootState,
	pendingMessagesReducer,
} from "./store/pending-messages.slice";
export { type PeopleRootState, peopleReducer } from "./store/people.slice";
export type { ChatMe, DirectConversation } from "./types/chat.types";
export type { AnswerLineViewModel } from "./types/message.types";
export { ChannelPickerView } from "./views/channel-picker.view";
export { ChatView } from "./views/chat.view";
export { ChatNavView } from "./views/chat-nav.view";
export { DirectPickerView } from "./views/direct-picker.view";
export { MeNavView } from "./views/me-nav.view";
export { AnswerLineView } from "./views/message.view";

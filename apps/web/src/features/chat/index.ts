// Public surface of the chat feature: talking in direct conversations and channels. Other features and the app shell
// import only from here.
export { registerChatFeature } from "./chat.feature";
export { chatEventTypes } from "./store/chat-events";
export { type ConversationsRootState, conversationsReducer } from "./store/conversations.slice";
export { type DraftsRootState, draftsReducer } from "./store/drafts.slice";
export {
	type HiddenThreadListsRootState,
	hiddenThreadListsReducer,
} from "./store/hidden-thread-lists.slice";
export {
	type PendingMessagesRootState,
	pendingMessagesReducer,
} from "./store/pending-messages.slice";
export { type PeopleRootState, peopleReducer } from "./store/people.slice";
export { ChatView } from "./views/chat.view";
export { ChatNavView } from "./views/chat-nav.view";
export { NewConversationView } from "./views/new-conversation.view";

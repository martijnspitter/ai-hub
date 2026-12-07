// Public surface of the chat feature: talking in direct conversations and channels. Other features and the app shell
// import only from here.

export { chatFeature } from "./chat.feature";
export { useChatMeRepository } from "./repositories/use-chat-me.repository";
export { useConversationsRepository } from "./repositories/use-conversations.repository";
export { conversationLabel } from "./services/conversation-label.mapper";
export { toThreadTitle } from "./services/thread-list.mapper";

export type { ChatMe, DirectConversation } from "./types/chat.types";
export type { AnswerLineViewModel } from "./types/message.types";
export { ChatView } from "./views/chat.view";
export { ChatNavView } from "./views/chat-nav.view";
export { MeNavView } from "./views/me-nav.view";
export { AnswerLineView } from "./views/message.view";

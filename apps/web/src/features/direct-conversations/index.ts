// Public surface of the direct-conversations feature: your direct conversations as a projection, who you are and act as,
// and starting or continuing one. Other features import only from here.

export { ListDirectConversationThreadsCommand } from "./commands/list-direct-conversation-threads.command";
export { ListDirectConversationsCommand } from "./commands/list-direct-conversations.command";
export { directConversationsFeature } from "./direct-conversations.feature";
export { useChatMeRepository } from "./repositories/use-chat-me.repository";
export {
	useConversationRepository,
	useConversationsRepository,
	useMyAgentNameRepository,
} from "./repositories/use-conversations.repository";
export { conversationLabel, participantHandles } from "./services/conversation-label.mapper";
export type { ChatMe, DirectConversation } from "./types/direct-conversation.types";

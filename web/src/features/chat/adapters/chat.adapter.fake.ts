// A chat adapter for handler tests: every method fails unless the test supplies it.
import type { IChatAdapter } from "./chat.adapter";

const unused = () => Promise.reject(new Error("not used"));

export function fakeChatAdapter(methods: Partial<IChatAdapter>): IChatAdapter {
	return {
		listDirectConversations: unused,
		createDirectConversation: unused,
		listDirectConversationThreads: unused,
		postMessage: unused,
		postDirectMessage: unused,
		replyToThread: unused,
		listUsers: unused,
		...methods,
	};
}

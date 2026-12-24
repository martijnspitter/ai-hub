// A direct conversations adapter for handler tests: every method fails unless the test supplies it.
import type { IDirectConversationsAdapter } from "./direct-conversations.adapter";

const unused = () => Promise.reject(new Error("not used"));

export function fakeDirectConversationsAdapter(
	methods: Partial<IDirectConversationsAdapter>,
): IDirectConversationsAdapter {
	return {
		listDirectConversations: unused,
		createDirectConversation: unused,
		listDirectConversationThreads: unused,
		...methods,
	};
}

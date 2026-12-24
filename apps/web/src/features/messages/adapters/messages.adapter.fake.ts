// A messages adapter for handler tests: every method fails unless the test supplies it.
import type { IMessagesAdapter } from "./messages.adapter";

const unused = () => Promise.reject(new Error("not used"));

export function fakeMessagesAdapter(methods: Partial<IMessagesAdapter>): IMessagesAdapter {
	return {
		postMessage: unused,
		postDirectMessage: unused,
		replyToThread: unused,
		...methods,
	};
}

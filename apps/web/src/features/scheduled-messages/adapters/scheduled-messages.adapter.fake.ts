// A scheduled-messages adapter for handler tests: every method fails unless the test supplies it.
import type { IScheduledMessagesAdapter } from "./scheduled-messages.adapter";

const unused = () => Promise.reject(new Error("not used"));

export function fakeScheduledMessagesAdapter(
	methods: Partial<IScheduledMessagesAdapter>,
): IScheduledMessagesAdapter {
	return {
		list: unused,
		schedule: unused,
		edit: unused,
		cancel: unused,
		sendNow: unused,
		...methods,
	};
}

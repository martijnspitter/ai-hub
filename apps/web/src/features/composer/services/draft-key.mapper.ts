import type { SendTarget } from "../types/composer.types";

/**
 * The key a composer's unsent text is kept under (so it survives a reload): the space and the thread it writes to.
 * Null while there is no place to write yet.
 */
export function draftKeyOf(target: SendTarget | null, threadId: string | null): string | null {
	if (!target) {
		return null;
	}
	let space: string;
	switch (target.kind) {
		case "channel":
			space = `channel:${target.channelId}`;
			break;
		case "direct":
			space = `direct:${target.conversationId}`;
			break;
		case "self":
			space = `self:${target.conversationId ?? target.partnerHandle}`;
			break;
	}
	return `composer:${space}:${threadId ?? "new"}`;
}

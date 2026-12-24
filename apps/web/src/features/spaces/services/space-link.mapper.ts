import { paths } from "@/shared/lib/paths";
import type { SpaceLink } from "../types/space.types";

/** The path of a space's chat, with a thread open when `threadId` is given: where a link, or closing a thread, goes. */
export function spacePath(link: SpaceLink, threadId: string | null = null): string {
	switch (link.kind) {
		case "channel":
			return threadId ? paths.channelThread(link.channel, threadId) : paths.channel(link.channel);
		case "direct":
			return threadId
				? paths.conversationThread(link.conversationId, threadId)
				: paths.conversation(link.conversationId);
		case "self":
			return threadId ? paths.meThread(threadId) : paths.me;
	}
}

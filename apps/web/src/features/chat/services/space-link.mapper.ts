import type { SpaceLink } from "../types/chat.types";

/** The path of a space's chat, the one `SpaceLinkView` links to without a thread: where closing a thread goes. */
export function spacePath(link: SpaceLink): string {
	switch (link.kind) {
		case "channel":
			return `/channels/${encodeURIComponent(link.channel)}`;
		case "direct":
			return `/direct/${encodeURIComponent(link.conversationId)}`;
		case "self":
			return "/me";
	}
}

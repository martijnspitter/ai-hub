import type { ReactNode } from "react";
import { paths } from "@/shared/lib/paths";
import { CommandLink } from "@/shared/ui/command-link";
import type { SpaceLink } from "../types/space.types";

export interface SpaceLinkProps {
	readonly link: SpaceLink;
	/** Open this thread beside the chat. */
	readonly threadId?: string | null;
	readonly className?: string;
	readonly activeClassName?: string;
	readonly onClick?: () => void;
	readonly children: ReactNode;
	readonly "aria-label"?: string;
}

/** A link to a channel's or direct conversation's chat, optionally with a thread open. */
export function SpaceLinkView({ link, threadId, ...props }: SpaceLinkProps) {
	return <CommandLink {...props} exact={Boolean(threadId)} href={hrefOf(link, threadId ?? null)} />;
}

function hrefOf(link: SpaceLink, threadId: string | null): string {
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

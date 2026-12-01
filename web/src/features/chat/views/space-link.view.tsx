import { Link } from "@tanstack/react-router";
import type { ReactNode } from "react";
import type { SpaceLink } from "../types/chat.types";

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
export function SpaceLinkView({ link, threadId, activeClassName, ...props }: SpaceLinkProps) {
	const activeProps = activeClassName ? { className: activeClassName } : {};
	const exact = { activeOptions: { exact: true }, activeProps };
	if (link.kind === "channel") {
		return threadId ? (
			<Link
				{...props}
				{...exact}
				to="/channels/$channel/threads/$threadId"
				params={{ channel: link.channel, threadId }}
			/>
		) : (
			<Link
				{...props}
				activeProps={activeProps}
				to="/channels/$channel"
				params={{ channel: link.channel }}
			/>
		);
	}
	if (link.kind === "direct") {
		return threadId ? (
			<Link
				{...props}
				{...exact}
				to="/direct/$conversationId/threads/$threadId"
				params={{ conversationId: link.conversationId, threadId }}
			/>
		) : (
			<Link
				{...props}
				activeProps={activeProps}
				to="/direct/$conversationId"
				params={{ conversationId: link.conversationId }}
			/>
		);
	}
	return threadId ? (
		<Link {...props} {...exact} to="/me/threads/$threadId" params={{ threadId }} />
	) : (
		<Link {...props} activeProps={activeProps} to="/me" />
	);
}

import type { ChatSpace } from "@/features/spaces";
import { OpenThreadView } from "@/features/threads";
import type { DiffSearch } from "@/shared/lib/panel";
import { TimelineView } from "./timeline.view";

/** A channel or direct conversation: its timeline, or, with a thread open, that thread beside the thread list. */
export function ChatView({
	space,
	threadId,
	messageId,
	panel,
	diff = {},
	archived = false,
}: {
	space: ChatSpace;
	threadId: string | null;
	/** The message to open the thread at (`?message=`). */
	messageId?: string;
	/** The side panel the URL shows (`?panel=`). */
	panel?: string;
	diff?: DiffSearch;
	/** A channel's "Archived" filter (`?archived=true`, #287): its archived threads instead of the live ones. */
	archived?: boolean;
}) {
	if (threadId) {
		return (
			<OpenThreadView
				space={space}
				threadId={threadId}
				messageId={messageId}
				panel={panel}
				diff={diff}
			/>
		);
	}
	return <TimelineView space={space} archived={archived} />;
}

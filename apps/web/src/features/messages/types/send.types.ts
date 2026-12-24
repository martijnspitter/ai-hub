import type { CommandFailure } from "@/core/commands/command";
import type { Actor } from "@/features/channels";

/** A message being sent: shown at once, replaced by the real one when `message.posted` arrives (ADR-0018). */
export interface PendingMessage {
	/** The command's idempotency key: retrying sends the same key, so the hub posts it once. */
	readonly clientId: string;
	readonly spaceId: string;
	/** The thread replied in; null for a new top-level message. */
	readonly threadId: string | null;
	readonly author: Actor;
	readonly body: string;
	readonly createdAt: string;
	readonly status: "sending" | "failed";
	readonly failure: CommandFailure | null;
	/** Set once the hub accepted it; the pending message disappears when that message shows up. */
	readonly messageId: string | null;
	/** The repo the new thread was started with (#522); kept so a retry sends it again. Omitted when none was chosen. */
	readonly repo?: string;
	/** The agents a direct message was for (#833); kept so a retry names them again. */
	readonly addressed?: readonly string[];
}

/** What a post command needs: where, what, and who to show it from until the event arrives. */
export interface SendInput {
	readonly spaceId: string;
	readonly threadId: string | null;
	readonly body: string;
	readonly author: Actor;
	/** A reply only: the open text ask for you in the thread that this reply answers (`answers_ask_id`, #271). */
	readonly answersAskId?: string;
	/** A new thread in a channel only (#522): the repo chosen for it, a normalised remote. Omitted follows the channel's. */
	readonly repo?: string;
	/** Hold it for the hub to post then, as you (#309, RFC 3339): the commands answer with the scheduled message's id. */
	readonly sendAt?: string;
	/** A new thread in a direct conversation only (#833): the handles of the agents it is for (`addressed`). */
	readonly addressed?: readonly string[];
}

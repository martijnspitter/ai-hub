import { formatDateTime } from "@/core/i18n/format";
import { translate } from "@/core/i18n/translate";
import type { Message } from "../types/channel.types";

/** A message as the views show it, with provenance like `hub read`: author (@handle) · harness · label · time. */
export interface MessageViewModel {
	readonly id: string;
	readonly author: string;
	readonly handle: string;
	readonly isAgent: boolean;
	/** Harness and session label, e.g. "claude-code · #13 agent CLI"; empty for messages without provenance. */
	readonly provenance: string;
	readonly time: string;
	readonly body: string;
}

export function toMessageViewModel(message: Message): MessageViewModel {
	return {
		id: message.id,
		author: message.author.display_name,
		handle: translate("actor.handle", { handle: message.author.handle }),
		isAgent: message.author.type === "agent",
		provenance: provenance(message),
		time: formatDateTime(message.createdAt),
		body: message.body,
	};
}

function provenance({ via }: Message): string {
	const harness = via?.harness ?? "";
	const label = via?.label ?? "";
	if (harness && label) {
		return translate("message.provenance", { harness, label });
	}
	return harness || label;
}

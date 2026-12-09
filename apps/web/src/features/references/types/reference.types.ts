import type { HubEventOf } from "@/core/store/events";
import type { BadgeTone } from "@/shared/ui/badge";

/**
 * A pull request or issue the thread mentions or links (#636). `state` is `unknown` when neither the org's GitHub
 * connection nor a card said; `source`, `author`, `reviewers` and `withheld` come with live state only (ADR-0037).
 */
export interface OverviewReference {
	readonly kind: string;
	readonly repo: string;
	readonly number: number;
	readonly url: string;
	readonly label: string;
	readonly title: string | null;
	readonly state: string;
	/** `webhook`, `fetch` or `card`; null while the state is unknown. A value a newer hub adds is kept. */
	readonly source: string | null;
	readonly author: string | null;
	readonly reviewers: readonly string[];
	/** Fields left out because they held a secret (`title`, `author`…). */
	readonly withheld: readonly string[];
	/** `message` or `branch`; null when the hub doesn't say. */
	readonly linkedBy: string | null;
}

export interface ReferenceRowViewModel {
	readonly key: string;
	readonly label: string;
	readonly title: string | null;
	readonly url: string;
	readonly kindLabel: string;
	readonly state: { readonly label: string; readonly tone: BadgeTone };
	/** "Opened by anna · Review asked of bob, carol"; null without live state. */
	readonly people: string | null;
	/** "Linked in a message" / "Linked by its branch"; null when the hub doesn't say. */
	readonly linkedBy: string | null;
	/** "withheld: secret detected" when the hub left a field out; null otherwise. */
	readonly withheld: string | null;
}

/** What `thread.linked_item_changed` says (#636, ADR-0037 decision 3). */
export type LinkedItemChanged = HubEventOf<"thread.linked_item_changed">["payload"];

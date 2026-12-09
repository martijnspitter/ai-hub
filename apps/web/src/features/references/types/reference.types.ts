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
	/** `message`, `branch`, `issue` or `link`; null when the hub doesn't say. */
	readonly linkedBy: string | null;
	/** `github` or `linear` (ADR-0037); null without live state. */
	readonly provider: string | null;
	/** Linear only: the team's own word for the issue's status ("In progress"), who it is assigned to, its priority. */
	readonly status: string | null;
	readonly assignee: string | null;
	readonly priority: string | null;
	/** A pull request's CI (ADR-0037 decision 4, #424): null while the hub knows of no check, and for an issue. */
	readonly ci: ReferenceCI | null;
}

/** What a pull request's checks add up to: `state` is `running`, `passed` or `failed` (a value a newer hub adds is kept). */
export interface ReferenceCI {
	readonly state: string;
	readonly done: number;
	readonly total: number;
	readonly failed: number;
}

export interface ReferenceRowViewModel {
	readonly key: string;
	readonly label: string;
	readonly title: string | null;
	readonly url: string;
	readonly kindLabel: string;
	readonly state: { readonly label: string; readonly tone: BadgeTone };
	/** A Linear issue: its key (`ENG-1234`), which the thread links or unlinks by; null for a pull request or GitHub issue. */
	readonly linearKey: string | null;
	/** "CI failed · 2 of 5": the checks of a pull request as a badge; null when the hub knows of no check. */
	readonly ci: CIBadge | null;
	/** "Opened by anna · Review asked of bob, carol"; null without live state. */
	readonly people: string | null;
	/** "Linked in a message" / "Linked by its branch"; null when the hub doesn't say. */
	readonly linkedBy: string | null;
	/** "Assigned to anna · High priority"; null for anything but a Linear issue that says either. */
	readonly linearFacts: string | null;
	/** "withheld: secret detected" when the hub left a field out; null otherwise. */
	readonly withheld: string | null;
}

/** What `thread.linked_item_changed` says (#636, ADR-0037 decision 3). */
export type LinkedItemChanged = HubEventOf<"thread.linked_item_changed">["payload"];

/** A pull request's CI as a badge (#646): in words, with its tone. */
export interface CIBadge {
	readonly label: string;
	readonly tone: BadgeTone;
}

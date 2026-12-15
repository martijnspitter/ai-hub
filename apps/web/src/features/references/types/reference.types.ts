import type { HubEventOf } from "@/core/store/events";
import type { components } from "@/shared/api/schema.gen";
import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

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
	/** An issue's status in the provider's own word ("In progress"): Linear's workflow status, GitHub's issue status (#761). */
	readonly status: string | null;
	/**
	 * What kind of status `status` is, which its look follows (never its name): GitHub's category (`backlog`, `planned`,
	 * `started`, `completed`, `not_planned`, `duplicate`) or Linear's state type (`triage`, `backlog`, `unstarted`,
	 * `started`, `completed`, `canceled`); null without one. A value a newer hub adds is kept.
	 */
	readonly stateType: string | null;
	/** Linear only: who the issue is assigned to, its priority. */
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
	readonly title: string | null;
	readonly url: string;
	/** `acme/web-app#12`, `linear:ENG-1234`: marks the tag's state and CI parts. */
	readonly itemKey: string;
	/** Its kind, state and, for a pull request, CI, as one tag (#729); without a state part while it is unknown. */
	readonly tag: ReferenceTagViewModel;
	/** A Linear issue: its key (`ENG-1234`), which the thread links or unlinks by; null for a pull request or GitHub issue. */
	readonly linearKey: string | null;
	/** "Opened by anna · Review asked of bob, carol"; null without live state. */
	readonly people: string | null;
	/** "Linked in a message" / "Linked by its branch"; null when the hub doesn't say. */
	readonly linkedBy: string | null;
	/** "Assigned to anna · High priority"; null for anything but a Linear issue that says either. */
	readonly linearFacts: string | null;
	/** "withheld: secret detected" when the hub left a field out; null otherwise. */
	readonly withheld: string | null;
}

/**
 * The status's kind (`state_type`, #761) that #763 adds to `ThreadReference` and `thread.linked_item_changed`: optional
 * here until its spec is merged and generated, then redundant (remove it with the next `make gen` that has it).
 */
type WithStateType<T> = T & { readonly state_type?: string };

/** A `ThreadReference` of the API. */
export type ThreadReference = WithStateType<components["schemas"]["ThreadReference"]>;

/** What `thread.linked_item_changed` says (#636, ADR-0037 decision 3). */
export type LinkedItemChanged = WithStateType<HubEventOf<"thread.linked_item_changed">["payload"]>;

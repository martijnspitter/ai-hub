import type { Reference } from "@/shared/lib/references";
import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

/** One pull request or issue the reference tag specimens draw (#729). */
export interface ReferenceTagSample {
	readonly key: string;
	readonly reference: Reference;
	readonly tag: ReferenceTagViewModel;
	/** The Overview row's second line: "Pull request". */
	readonly subtitle: string;
}

/** A line of the matrix: one state, every CI result ("Pull request · Merged"). */
export interface ReferenceTagSampleGroup {
	readonly key: string;
	readonly label: string;
	readonly samples: readonly ReferenceTagSample[];
}

/** A sentence with a tag of each kind in it, as a message has them. */
export interface ReferenceTagProse {
	readonly parts: readonly [string, string, string, string];
	readonly tags: readonly [ReferenceTagSample, ReferenceTagSample, ReferenceTagSample];
}

export interface ReferenceTagSpecimens {
	readonly description: string;
	/** Every state, with no title (the state's look alone). */
	readonly groups: readonly ReferenceTagSampleGroup[];
	readonly prose: ReferenceTagProse;
	/**
	 * "View diff" at the end of a pull request's tag (#445): in a message, in the Overview and on a phone's width, one
	 * tag with its request on its way (`pendingKey`).
	 */
	readonly diffAction: {
		readonly description: string;
		readonly pendingKey: string;
		readonly groups: readonly ReferenceTagSampleGroup[];
		readonly prose: ReferenceTagProse;
	};
	/**
	 * A commit's tag (#850): no state and no CI, its short sha and its first line once the hub knows it, and the same View
	 * diff as a pull request's. Shown in a message, in the Overview and on a phone's width.
	 */
	readonly commits: {
		readonly description: string;
		readonly pendingKey: string;
		readonly groups: readonly ReferenceTagSampleGroup[];
		readonly prose: ReferenceTagProse;
	};
	/** The title (#835): long, short, none, withheld, with a long repo; in a sentence; the same on a phone's width. */
	readonly titles: {
		readonly description: string;
		readonly groups: readonly ReferenceTagSampleGroup[];
		readonly prose: ReferenceTagProse;
	};
}

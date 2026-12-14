import type { Reference } from "@/shared/lib/references";
import type { ReferenceTagViewModel } from "@/shared/ui/reference-tag";

/** One pull request or issue the reference tag specimens draw (#729). */
export interface ReferenceTagSample {
	readonly key: string;
	readonly reference: Reference;
	readonly tag: ReferenceTagViewModel;
	/** The Overview row's second line: "Pull request · Retry flaky uploads". */
	readonly subtitle: string;
}

/** A line of the matrix: one state, every CI result ("Pull request · Merged"). */
export interface ReferenceTagSampleGroup {
	readonly key: string;
	readonly label: string;
	readonly samples: readonly ReferenceTagSample[];
}

export interface ReferenceTagSpecimens {
	readonly description: string;
	readonly groups: readonly ReferenceTagSampleGroup[];
	/** A sentence with a tag of each kind in it, as a message has them. */
	readonly prose: {
		readonly parts: readonly [string, string, string, string];
		readonly tags: readonly [ReferenceTagSample, ReferenceTagSample, ReferenceTagSample];
	};
}

import type { Reference } from "@/shared/lib/references";
import type {
	ReferenceTagCI,
	ReferenceTagKind,
	ReferenceTagState,
	ReferenceTagVariant,
} from "@/shared/ui/reference-tag";

/** One pull request or issue the reference tag specimens draw (#729). */
export interface ReferenceTagSample {
	readonly key: string;
	readonly kind: ReferenceTagKind;
	readonly kindLabel: string;
	readonly reference: Reference;
	/** The Overview row's second line: "Pull request · Retry flaky uploads". */
	readonly subtitle: string;
	readonly state: ReferenceTagState | null;
	readonly ci: ReferenceTagCI | null;
}

/** A line of the matrix: one state, every CI result ("Pull request · Merged"). */
export interface ReferenceTagSampleGroup {
	readonly key: string;
	readonly label: string;
	readonly samples: readonly ReferenceTagSample[];
}

interface ReferenceTagVariantSample {
	readonly variant: ReferenceTagVariant;
	readonly name: string;
	readonly description: string;
}

export interface ReferenceTagSpecimens {
	readonly variants: readonly ReferenceTagVariantSample[];
	readonly groups: readonly ReferenceTagSampleGroup[];
	/** A sentence with a tag of each kind in it, as a message has them. */
	readonly prose: {
		readonly parts: readonly [string, string, string, string];
		readonly tags: readonly [ReferenceTagSample, ReferenceTagSample, ReferenceTagSample];
	};
}

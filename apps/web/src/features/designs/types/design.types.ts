/** Who posted an artifact: a person or their agent. */
interface ArtifactAuthor {
	readonly id: string;
	readonly displayName: string;
}

/**
 * An artifact (ADR-0039, `get_artifact`): immutable content a thread keeps beside its messages. The kinds are `design`
 * (`text/html`, shown by this feature) and `diff` (ADR-0036, `application/vnd.ai-hub.diff+json`, the diff view's).
 * `versions` is its chain, oldest to newest, itself included; a withdrawn artifact keeps its metadata and loses its
 * content.
 */
export interface Artifact {
	readonly id: string;
	readonly kind: "design" | "diff";
	readonly threadId: string;
	readonly author: ArtifactAuthor;
	readonly name: string;
	readonly rationale: string | null;
	readonly mediaType: string;
	readonly size: number;
	readonly sha256: string;
	readonly supersedes: string | null;
	/** A diff's head commit (#849), when it has one: what a comparison with another version is asked of the source with. */
	readonly revision: string | null;
	/** Set on a diff that is the comparison of two versions of another (#849): the versions it compares. In no chain. */
	readonly compare: { readonly from: string; readonly to: string } | null;
	readonly versions: readonly string[];
	readonly withdrawnAt: string | null;
	readonly createdAt: string;
	/** Where its HTML is loaded from (`get_artifact_content`): not a field of the API, the adapter says where it is. */
	readonly contentUrl: string;
}

/** A read of an artifact the hub refused, with the problem code it gave (`artifact_not_found`…). */
export interface ArtifactReadFailure {
	readonly id: string;
	readonly code: string;
}

/** The design preview's own viewport, which the frame scales into the card. */
export const previewViewport = { width: 1024, height: 640 } as const;

/** One entry of a `design@1` card: the artifact's id with the name and rationale the card carries. */
export interface DesignCardEntry {
	readonly id: string;
	readonly name: string;
	readonly rationale: string | null;
}

/** The widths the full-size view previews a design at: a phone, a tablet, the whole page. */
export type DesignWidth = "phone" | "tablet" | "desktop";

/** What is chosen in one full-size view (by view scope). */
export interface DesignViewerState {
	readonly width: DesignWidth;
	/** Side by side with the neighbouring version. */
	readonly compare: boolean;
}

export const initialDesignViewer: DesignViewerState = { width: "desktop", compare: false };

/** The `change_design_viewer` payload. */
export interface DesignViewerChange {
	readonly scope: string;
	readonly change: Partial<DesignViewerState>;
}

/** One tile of the card: a variant's live preview, or what stands in for it. */
export interface DesignTileViewModel {
	readonly id: string;
	readonly name: string;
	readonly rationale: string | null;
	/** Opens the variant full size, with its siblings. */
	readonly href: string;
	readonly state: "loading" | "failed" | "ready" | "withdrawn";
	/** Why a `failed` tile failed, in words; empty otherwise. */
	readonly failure: string;
	/** The preview frame's URL; null unless `ready`. */
	readonly src: string | null;
	/** "Open B · Compact full size". */
	readonly openLabel: string;
}

/** A width preset button of the full-size view. */
export interface DesignWidthViewModel {
	readonly id: DesignWidth;
	readonly label: string;
	/** "Phone · 390 px". */
	readonly hint: string;
	readonly pressed: boolean;
}

/** A link to another variant or version of the viewer. */
export interface DesignLinkViewModel {
	readonly id: string;
	readonly label: string;
	readonly href: string;
	readonly current: boolean;
}

/** One frame of the full-size view: the design, or two of them when comparing. */
export interface DesignFrameViewModel {
	readonly key: string;
	/** "Version 2" while comparing; empty otherwise. */
	readonly caption: string;
	readonly title: string;
	readonly src: string;
}

export interface DesignViewerViewModel {
	readonly state: "loading" | "failed" | "ready" | "withdrawn";
	/** Why a `failed` view failed, in words; empty otherwise. */
	readonly failure: string;
	readonly title: string;
	readonly rationale: string | null;
	/** "Posted by Anna's agent · Dec 16, 2026, 10:41 AM". */
	readonly meta: string;
	/** The thread the design lives in; null while unknown. */
	readonly threadHref: string | null;
	readonly widths: readonly DesignWidthViewModel[];
	/** The pixel width of the chosen preset; null for the whole page. */
	readonly frameWidth: number | null;
	/** The card's other variants; empty without siblings. */
	readonly variants: readonly DesignLinkViewModel[];
	/** The chain of versions; empty with one. */
	readonly versions: readonly DesignLinkViewModel[];
	/** "Version 2 of 3". */
	readonly versionLabel: string;
	readonly compare: {
		readonly available: boolean;
		readonly on: boolean;
	};
	readonly frames: readonly DesignFrameViewModel[];
}

/** What the full-size view's controls call. */
export interface DesignViewerHandlers {
	readonly onWidth: (width: DesignWidth) => void;
	readonly onToggleCompare: () => void;
}

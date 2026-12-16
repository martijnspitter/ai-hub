import { translate } from "@/core/i18n/translate";
import { isRecord } from "@/shared/lib/guards";
import { paths } from "@/shared/lib/paths";
import type { Artifact, DesignCardEntry, DesignTileViewModel } from "../types/design.types";

/**
 * The entries of a `design@1` card (ADR-0039: `{"artifacts": [{id, name, rationale}]}`, one to three), or null when its
 * data doesn't have that shape: the message body then stands for the card.
 */
export function toDesignEntries(data: unknown): readonly DesignCardEntry[] | null {
	if (!isRecord(data) || !Array.isArray(data.artifacts) || data.artifacts.length === 0) {
		return null;
	}
	const entries: DesignCardEntry[] = [];
	for (const item of data.artifacts) {
		if (!isRecord(item) || typeof item.id !== "string" || typeof item.name !== "string") {
			return null;
		}
		entries.push({
			id: item.id,
			name: item.name,
			rationale:
				typeof item.rationale === "string" && item.rationale !== "" ? item.rationale : null,
		});
	}
	return entries;
}

/** The hub's problem codes a reader of a design can meet, and what each says. */
const failureCopy = {
	artifact_not_found: "designs.failed.notFound",
	artifact_content_missing: "designs.failed.contentMissing",
} as const;

/** The code the hub gives for a design that was taken back: the design is withdrawn, not broken. */
const WITHDRAWN_CODE = "artifact_withdrawn";

/** Whether the hub said, by refusing a read, that the design is withdrawn. */
export function isWithdrawnCode(code: string | undefined): boolean {
	return code === WITHDRAWN_CODE;
}

/** Why a read of a design failed, in our words for the codes we know and a plain sentence for the rest. */
export function toDesignFailure(code: string | undefined): string {
	const key = code && code in failureCopy ? failureCopy[code as keyof typeof failureCopy] : null;
	return translate(key ?? "designs.failed.other");
}

/** What a tile of a card needs: its entry, the card's other designs, and what is known of its artifact. */
interface TileInput {
	readonly entry: DesignCardEntry;
	/** The ids of every design of the card, in order. */
	readonly siblings: readonly string[];
	readonly artifact: Artifact | undefined;
	/** The read of the artifact failed. */
	readonly failed: boolean;
	/** The problem code the hub refused it with, when it did. */
	readonly failureCode?: string | undefined;
	readonly openLabel: string;
}

/** One tile of a card: what its variant shows now (loading, ready with its preview, withdrawn) and where it opens. */
export function toDesignTile({
	entry,
	siblings,
	artifact,
	failed,
	failureCode,
	openLabel,
}: TileInput): DesignTileViewModel {
	let state: DesignTileViewModel["state"] = failed ? "failed" : "loading";
	if (failed && isWithdrawnCode(failureCode)) {
		state = "withdrawn";
	}
	if (artifact) {
		state = artifact.withdrawnAt === null ? "ready" : "withdrawn";
	}
	return {
		id: entry.id,
		name: entry.name,
		rationale: entry.rationale,
		href: paths.design(entry.id, siblings),
		state,
		failure: state === "failed" ? toDesignFailure(failureCode) : "",
		src: artifact && state === "ready" ? artifact.contentUrl : null,
		openLabel,
	};
}

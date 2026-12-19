import type { Artifact } from "@/features/designs";
import type { DiffDocument } from "@/features/diff-code";
import type { DiffRecord } from "../types/diff.types";

/** A diff as the view draws it: the document under its artifact's id and chain; the artifact's name stands in for a missing title. */
export function toDiffRecord(
	artifact: Artifact | undefined,
	document: DiffDocument | undefined,
): DiffRecord | undefined {
	return artifact && document
		? {
				id: artifact.id,
				author: artifact.author.displayName,
				document: { ...document, title: document.title || artifact.name },
				versions: artifact.versions,
			}
		: undefined;
}

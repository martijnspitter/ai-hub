import { HubApiProblem } from "@/core/adapters/hub-api.adapter";
import type { DiffRecord, IDiffsAdapter } from "@/features/diffs";
import { toDiffDocument } from "../services/diff-document.mapper";
import { fixtureDiffs } from "./diff-fixtures";

const author = { id: "usr_fixture_agent", displayName: "Anna's agent" } as const;

/** The stand-in (#443): serves the fixture diffs, read through the same mapper the hub's content will be. */
export function createInMemoryDiffsAdapter(): IDiffsAdapter {
	const records = new Map<string, DiffRecord>();
	for (const { versions, wire } of fixtureDiffs) {
		const document = toDiffDocument(wire);
		if (document) {
			records.set(document.id, {
				document,
				versions,
				author,
				createdAt: "2026-12-18T10:41:00.000Z",
			});
		}
	}
	return {
		async get(id) {
			const record = records.get(id);
			if (!record) {
				throw new HubApiProblem({
					type: "about:blank",
					title: "Not found",
					status: 404,
					code: "artifact_not_found",
					hint: "Open it from the message that carries it.",
				});
			}
			return record;
		},
	};
}

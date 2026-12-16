import { describe, expect, it } from "vitest";
import { signedOut } from "@/core/store/session";
import type { Artifact } from "../../types/design.types";
import { artifactLoaded, designsReducer, selectArtifacts } from "../designs.slice";

const art = (extra: Partial<Artifact> = {}): Artifact => ({
	id: "art_a",
	kind: "design",
	threadId: "msg_root",
	author: { id: "agt_anna", displayName: "Anna's agent" },
	name: "A",
	rationale: null,
	mediaType: "text/html",
	size: 1,
	sha256: "x",
	supersedes: null,
	versions: ["art_a"],
	withdrawnAt: null,
	createdAt: "2026-12-16T09:41:00Z",
	contentUrl: "/v1/artifacts/art_a/content",
	...extra,
});

describe("designs slice", () => {
	it("keeps the artifacts it read, by id", () => {
		const state = designsReducer(undefined, artifactLoaded(art()));
		expect(selectArtifacts({ designs: state }).art_a?.name).toBe("A");
	});

	it("takes a read that found the design withdrawn, and never un-withdraws it", () => {
		let state = designsReducer(undefined, artifactLoaded(art()));
		state = designsReducer(state, artifactLoaded(art({ withdrawnAt: "2026-12-16T11:00:00Z" })));
		expect(state.art_a?.withdrawnAt).not.toBeNull();
		state = designsReducer(state, artifactLoaded(art()));
		expect(state.art_a?.withdrawnAt).not.toBeNull();
	});

	it("forgets everything on sign-out", () => {
		const state = designsReducer(designsReducer(undefined, artifactLoaded(art())), signedOut());
		expect(state).toEqual({});
	});
});
